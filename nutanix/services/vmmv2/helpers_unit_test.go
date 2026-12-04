package vmmv2

import (
	"errors"
	"testing"

	"github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/ahv/config"
	"github.com/stretchr/testify/require"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

func TestUnitIsVmmEtagMismatchErr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "other", err: errors.New("connection reset"), want: false},
		{name: "if-match", err: errors.New("If-Match header value passed"), want: true},
		{name: "etag mismatch", err: errors.New("VM_ETAG_MISMATCH"), want: true},
		{name: "vmm code", err: errors.New("VMM-30303"), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, isVmmEtagMismatchErr(tt.err))
		})
	}
}

// apiDisk returns a disk as GetDiskById returns it for a disk cloned from an image.
func apiDisk(sizeBytes int64) config.Disk {
	dataSource := config.NewDataSource()
	imageRef := config.NewImageReference()
	imageRef.ImageExtId = utils.StringPtr("image-1")
	dataSource.Reference = config.NewOneOfDataSourceReference()
	dataSource.Reference.SetValue(*imageRef)

	container := config.NewVmDiskContainerReference()
	container.ExtId = utils.StringPtr("container-1")

	vmDisk := config.NewVmDisk()
	vmDisk.DiskExtId = utils.StringPtr("vmdisk-1")
	vmDisk.DiskSizeBytes = utils.Int64Ptr(sizeBytes)
	vmDisk.DataSource = dataSource
	vmDisk.StorageContainer = container
	vmDisk.SerialId = utils.StringPtr("serial-1")

	address := config.NewDiskAddress()
	address.BusType = config.DISKBUSTYPE_SCSI.Ref()
	address.Index = utils.IntPtr(0)

	disk := config.NewDisk()
	disk.ExtId = utils.StringPtr("disk-1")
	disk.DiskAddress = address
	disk.BackingInfo = config.NewOneOfDiskBackingInfo()
	disk.BackingInfo.SetValue(*vmDisk)
	return *disk
}

// configDisk returns a disk as expandDisk builds it from the configuration.
func configDisk(sizeBytes int64, flashMode *bool) config.Disk {
	disk := apiDisk(sizeBytes)
	vmDisk, _ := backingVMDisk(disk.BackingInfo)
	vmDisk.SerialId = nil
	if flashMode != nil {
		vmDisk.StorageConfig = config.NewVmDiskStorageConfig()
		vmDisk.StorageConfig.IsFlashModeEnabled = flashMode
	}
	disk.BackingInfo = config.NewOneOfDiskBackingInfo()
	disk.BackingInfo.SetValue(vmDisk)
	return disk
}

func TestUnitBuildDiskUpdateSpec(t *testing.T) {
	t.Parallel()

	const gib = int64(1024 * 1024 * 1024)

	t.Run("resize keeps the current data source and container", func(t *testing.T) {
		t.Parallel()
		current := apiDisk(10 * gib)
		currentVMDisk, _ := backingVMDisk(current.BackingInfo)
		body, changed := buildDiskUpdateSpec(current, configDisk(20*gib, nil))
		require.True(t, changed)

		vmDisk, ok := backingVMDisk(body.BackingInfo)
		require.True(t, ok)
		require.Equal(t, 20*gib, *vmDisk.DiskSizeBytes)
		require.NotNil(t, vmDisk.DataSource)
		require.NotNil(t, vmDisk.StorageContainer)
		require.Equal(t, currentVMDisk.DataSource, vmDisk.DataSource)
		require.Equal(t, currentVMDisk.StorageContainer, vmDisk.StorageContainer)
		require.Equal(t, "vmdisk-1", *vmDisk.DiskExtId)
		require.Equal(t, "serial-1", *vmDisk.SerialId)
		require.Equal(t, "disk-1", *body.ExtId)
		require.Equal(t, config.DISKBUSTYPE_SCSI, *body.DiskAddress.BusType)
		require.Equal(t, 0, *body.DiskAddress.Index)
	})

	t.Run("current disk is not modified", func(t *testing.T) {
		t.Parallel()
		current := apiDisk(10 * gib)
		buildDiskUpdateSpec(current, configDisk(20*gib, nil))

		vmDisk, _ := backingVMDisk(current.BackingInfo)
		require.Equal(t, 10*gib, *vmDisk.DiskSizeBytes)
		require.NotNil(t, vmDisk.DataSource)
		require.NotNil(t, vmDisk.StorageContainer)
	})

	t.Run("same size is not a change", func(t *testing.T) {
		t.Parallel()
		_, changed := buildDiskUpdateSpec(apiDisk(10*gib), configDisk(10*gib, nil))
		require.False(t, changed)
	})

	t.Run("flash mode off matches an unset storage config", func(t *testing.T) {
		t.Parallel()
		body, changed := buildDiskUpdateSpec(apiDisk(10*gib), configDisk(10*gib, utils.BoolPtr(false)))
		require.False(t, changed)
		vmDisk, _ := backingVMDisk(body.BackingInfo)
		require.Nil(t, vmDisk.StorageConfig)
	})

	t.Run("flash mode on is a change", func(t *testing.T) {
		t.Parallel()
		body, changed := buildDiskUpdateSpec(apiDisk(10*gib), configDisk(10*gib, utils.BoolPtr(true)))
		require.True(t, changed)
		vmDisk, _ := backingVMDisk(body.BackingInfo)
		require.True(t, *vmDisk.StorageConfig.IsFlashModeEnabled)
	})

	t.Run("address change is applied", func(t *testing.T) {
		t.Parallel()
		desired := configDisk(10*gib, nil)
		desired.DiskAddress.Index = utils.IntPtr(1)
		body, changed := buildDiskUpdateSpec(apiDisk(10*gib), desired)
		require.True(t, changed)
		require.Equal(t, 1, *body.DiskAddress.Index)
	})

	t.Run("volume group disk is sent as configured", func(t *testing.T) {
		t.Parallel()
		vg := config.NewADSFVolumeGroupReference()
		vg.VolumeGroupExtId = utils.StringPtr("vg-1")
		current := config.NewDisk()
		current.ExtId = utils.StringPtr("disk-1")
		current.BackingInfo = config.NewOneOfDiskBackingInfo()
		current.BackingInfo.SetValue(*vg)

		desired := *current
		desired.DiskAddress = config.NewDiskAddress()
		body, changed := buildDiskUpdateSpec(*current, desired)
		require.True(t, changed)
		require.Equal(t, desired, body)
	})
}

func TestUnitHasNonEmptyBlock(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		m    map[string]interface{}
		key  string
		want bool
	}{
		{name: "nil map", m: nil, key: "x", want: false},
		{name: "empty", m: map[string]interface{}{}, key: "x", want: false},
		{name: "populated", m: map[string]interface{}{"x": []interface{}{map[string]interface{}{"a": 1}}}, key: "x", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, hasNonEmptyBlock(tt.m, tt.key))
		})
	}
}

func TestUnitVolumeGroupExtIDFromBackingInfo(t *testing.T) {
	t.Parallel()

	t.Run("nil", func(t *testing.T) {
		t.Parallel()
		require.Equal(t, "", volumeGroupExtIDFromBackingInfo(nil))
	})
	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		require.Equal(t, "", volumeGroupExtIDFromBackingInfo([]interface{}{}))
	})
	t.Run("populated", func(t *testing.T) {
		t.Parallel()
		got := volumeGroupExtIDFromBackingInfo([]interface{}{
			map[string]interface{}{
				"adfs_volume_group_reference": []interface{}{
					map[string]interface{}{"volume_group_ext_id": "vg-1"},
				},
			},
		})
		require.Equal(t, "vg-1", got)
	})
}
