package vmmv2

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"reflect"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	import2 "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/config"
	import4 "github.com/nutanix/ntnx-api-golang-clients/prism-go-client/v4/models/prism/v4/request/tasks"
	import1 "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/prism/v4/config"
	"github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/ahv/config"
	import3 "github.com/nutanix/ntnx-api-golang-clients/vmm-go-client/v4/models/vmm/v4/request/vm"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/common"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v4/vmm"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

const (
	delay = 5 * time.Second

	// defaultWaitForIPTimeoutMinutes is the default for the wait_for_ip_timeout argument,
	// in minutes. It preserves the 5 minute IP wait this resource has always used.
	defaultWaitForIPTimeoutMinutes = 5

	// maxWaitForIPTimeoutMinutes bounds wait_for_ip_timeout so the wait fits inside the
	// SDK's 20 minute create timeout (this resource declares no Timeouts) together with
	// the VM create, power-on and waitForIPReadMargin.
	maxWaitForIPTimeoutMinutes = 15

	// waitForIPReadMargin is kept free of the create deadline for the read that follows
	// the IP wait, so a long wait cannot leave create without time to finish.
	waitForIPReadMargin = 2 * time.Minute

	// defaultWaitForIPRoutable is the default for the wait_for_ip_routable argument:
	// skip APIPA/link-local addresses while waiting for the guest to report an IP.
	defaultWaitForIPRoutable = true
)

func ResourceNutanixVirtualMachineV2() *schema.Resource {
	r := &schema.Resource{
		CreateContext: ResourceNutanixVirtualMachineV2Create,
		ReadContext:   ResourceNutanixVirtualMachineV2Read,
		UpdateContext: ResourceNutanixVirtualMachineV2Update,
		DeleteContext: ResourceNutanixVirtualMachineV2Delete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"ext_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"source": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"entity_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"VM", "VM_RECOVERY_POINT"}, false),
						},
						"ext_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"create_from": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"template_reference": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ext_id": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
									"version_id": {
										Type:     schema.TypeString,
										Optional: true,
										ForceNew: true,
									},
								},
							},
						},
						"vm_reference": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ext_id": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
								},
							},
						},
					},
				},
			},
			"num_sockets": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"num_cores_per_socket": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"num_threads_per_core": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"num_numa_nodes": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"memory_size_bytes": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"is_vcpu_hard_pinning_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"is_cpu_passthrough_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"enabled_cpu_features": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"is_memory_overcommit_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"is_gpu_console_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"is_cpu_hotplug_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"is_scsi_controller_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"generation_uuid": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"bios_uuid": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"categories": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
				Set: schema.HashResource(&schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				}),
			},
			"project": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"ownership_info": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"owner": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ext_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"host": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"cluster": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			// not present in API reference
			"availability_zone": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"guest_customization": schemaForGuestCustomization(),
			"guest_tools": {
				Type:             schema.TypeList,
				Optional:         true,
				DiffSuppressFunc: keepInheritedWhenUnset("guest_tools"),
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"is_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"capabilities": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Schema{
								Type:         schema.TypeString,
								ValidateFunc: validation.StringInSlice([]string{"SELF_SERVICE_RESTORE", "VSS_SNAPSHOT"}, false),
							},
						},
						"version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"is_installed": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"is_iso_inserted": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"available_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"guest_os_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"is_reachable": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"is_vss_snapshot_capable": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"is_vm_mobility_drivers_installed": {
							Type:     schema.TypeBool,
							Computed: true,
						},
					},
				},
			},
			"hardware_clock_timezone": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"is_branding_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"boot_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"legacy_boot": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"boot_device": {
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"boot_device_disk": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"disk_address": {
																Type:     schema.TypeList,
																Optional: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"bus_type": {
																			Type:         schema.TypeString,
																			Optional:     true,
																			ValidateFunc: validation.StringInSlice([]string{"SCSI", "SPAPR", "PCI", "IDE", "SATA"}, false),
																		},
																		"index": {
																			Type:     schema.TypeInt,
																			Optional: true,
																		},
																	},
																},
															},
														},
													},
												},
												"boot_device_nic": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"mac_address": {
																Type:     schema.TypeString,
																Optional: true,
															},
														},
													},
												},
											},
										},
									},
									"boot_order": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
								},
							},
						},
						"uefi_boot": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"is_secure_boot_enabled": {
										Type:     schema.TypeBool,
										Optional: true,
										Computed: true,
									},
									"nvram_device": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"backing_storage_info": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"disk_ext_id": {
																Type:     schema.TypeString,
																Computed: true,
															},
															"disk_size_bytes": {
																Type:     schema.TypeInt,
																Optional: true,
																Computed: true,
															},
															"storage_container": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"ext_id": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																	},
																},
															},
															"storage_config": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"is_flash_mode_enabled": {
																			Type:     schema.TypeBool,
																			Optional: true,
																			Computed: true,
																		},
																	},
																},
															},
															"data_source": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"reference": {
																			Type:     schema.TypeList,
																			Optional: true,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"image_reference": {
																						Type:     schema.TypeList,
																						Optional: true,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"image_ext_id": {
																									Type:     schema.TypeString,
																									Optional: true,
																									Computed: true,
																								},
																							},
																						},
																					},
																					"vm_disk_reference": {
																						Type:     schema.TypeList,
																						Optional: true,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"disk_ext_id": {
																									Type:     schema.TypeString,
																									Optional: true,
																									Computed: true,
																								},
																								"disk_address": {
																									Type:     schema.TypeList,
																									Optional: true,
																									Computed: true,
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"bus_type": {
																												Type:     schema.TypeString,
																												Optional: true,
																												Computed: true,
																												ValidateFunc: validation.StringInSlice([]string{
																													"SCSI", "SPAPR", "PCI",
																													"IDE", "SATA",
																												}, false),
																											},
																											"index": {
																												Type:     schema.TypeInt,
																												Optional: true,
																												Computed: true,
																											},
																										},
																									},
																								},
																								"vm_reference": {
																									Type:     schema.TypeList,
																									Optional: true,
																									Computed: true,
																									Elem: &schema.Resource{
																										Schema: map[string]*schema.Schema{
																											"ext_id": {
																												Type:     schema.TypeString,
																												Optional: true,
																												Computed: true,
																											},
																										},
																									},
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																	},
																},
															},
															"is_migration_in_progress": {
																Type:     schema.TypeBool,
																Computed: true,
															},
															"serial_id": {
																Type:     schema.TypeString,
																Computed: true,
															},
														},
													},
												},
											},
										},
									},
									"boot_device": {
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"boot_device_disk": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"disk_address": {
																Type:     schema.TypeList,
																Optional: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"bus_type": {
																			Type:         schema.TypeString,
																			Optional:     true,
																			ValidateFunc: validation.StringInSlice([]string{"SCSI", "SPAPR", "PCI", "IDE", "SATA"}, false),
																		},
																		"index": {
																			Type:     schema.TypeInt,
																			Optional: true,
																		},
																	},
																},
															},
														},
													},
												},
												"boot_device_nic": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"mac_address": {
																Type:     schema.TypeString,
																Optional: true,
															},
														},
													},
												},
											},
										},
									},
									"boot_order": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Schema{
											Type:         schema.TypeString,
											ValidateFunc: validation.StringInSlice([]string{"CDROM", "DISK", "NETWORK"}, false),
										},
									},
								},
							},
						},
					},
				},
			},
			"is_vga_console_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"machine_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"PSERIES", "Q35", "PC"}, false),
			},
			"power_state": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "ON",
				ValidateFunc: validation.StringInSlice([]string{"ON", "OFF", "PAUSED", "UNDETERMINED"}, false),
			},
			"wait_for_ip_timeout": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      defaultWaitForIPTimeoutMinutes,
				ValidateFunc: validation.IntBetween(0, maxWaitForIPTimeoutMinutes),
				Description:  "Minutes to wait, when the VM is created with power_state = \"ON\", for it to report a usable IPv4 address. 0 disables the wait; at most 15, so the wait fits within create's 20 minute limit.",
			},
			"wait_for_ip_routable": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     defaultWaitForIPRoutable,
				Description: "When waiting for an IP (see wait_for_ip_timeout), ignore IPv4 link-local (APIPA, 169.254.0.0/16) addresses, which a guest can assign itself before DHCP completes. No other check is made (no default gateway test). Set false to accept an APIPA address too.",
			},
			"vtpm_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"is_vtpm_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"version": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"is_agent_vm": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"apc_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"is_apc_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"cpu_model": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ext_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"storage_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"is_flash_mode_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"qos_config": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"throttled_iops": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"disks": {
				Type:             schema.TypeList,
				Optional:         true,
				DiffSuppressFunc: keepInheritedWhenUnset("disks"),
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"disk_address": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"bus_type": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ValidateFunc: validation.StringInSlice([]string{
											"SCSI", "SPAPR", "PCI",
											"IDE", "SATA",
										}, false),
									},
									"index": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"backing_info": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"vm_disk": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"disk_ext_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"disk_size_bytes": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"storage_container": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"ext_id": {
																Type:     schema.TypeString,
																Optional: true,
																Computed: true,
															},
														},
													},
												},
												"storage_config": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"is_flash_mode_enabled": {
																Type:     schema.TypeBool,
																Optional: true,
																Computed: true,
															},
														},
													},
												},
												"data_source": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"reference": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"image_reference": {
																			Type:     schema.TypeList,
																			Optional: true,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"image_ext_id": {
																						Type:     schema.TypeString,
																						Optional: true,
																						Computed: true,
																					},
																				},
																			},
																		},
																		"vm_disk_reference": {
																			Type:     schema.TypeList,
																			Optional: true,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"disk_ext_id": {
																						Type:     schema.TypeString,
																						Optional: true,
																						Computed: true,
																					},
																					"disk_address": {
																						Type:     schema.TypeList,
																						Optional: true,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"bus_type": {
																									Type:     schema.TypeString,
																									Optional: true,
																									Computed: true,
																									ValidateFunc: validation.StringInSlice([]string{
																										"SCSI", "SPAPR", "PCI",
																										"IDE", "SATA",
																									}, false),
																								},
																								"index": {
																									Type:     schema.TypeInt,
																									Optional: true,
																									Computed: true,
																								},
																							},
																						},
																					},
																					"vm_reference": {
																						Type:     schema.TypeList,
																						Optional: true,
																						Computed: true,
																						Elem: &schema.Resource{
																							Schema: map[string]*schema.Schema{
																								"ext_id": {
																									Type:     schema.TypeString,
																									Optional: true,
																									Computed: true,
																								},
																							},
																						},
																					},
																				},
																			},
																		},
																	},
																},
															},
														},
													},
												},
												"is_migration_in_progress": {
													Type:     schema.TypeBool,
													Computed: true,
												},
												"serial_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"adfs_volume_group_reference": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"volume_group_ext_id": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"cd_roms": {
				Type:             schema.TypeList,
				Optional:         true,
				DiffSuppressFunc: keepInheritedWhenUnset("cd_roms"),
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"disk_address": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"bus_type": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ValidateFunc: validation.StringInSlice([]string{"IDE", "SATA"}, false),
									},
									"index": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"backing_info": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"disk_ext_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"disk_size_bytes": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
									"storage_container": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"ext_id": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"storage_config": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"is_flash_mode_enabled": {
													Type:     schema.TypeBool,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"data_source": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"reference": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"image_reference": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"image_ext_id": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																	},
																},
															},
															"vm_disk_reference": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"disk_ext_id": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																		"disk_address": {
																			Type:     schema.TypeList,
																			Optional: true,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"bus_type": {
																						Type:     schema.TypeString,
																						Optional: true,
																						Computed: true,
																						ValidateFunc: validation.StringInSlice([]string{
																							"SCSI", "SPAPR", "PCI",
																							"IDE", "SATA",
																						}, false),
																					},
																					"index": {
																						Type:     schema.TypeInt,
																						Optional: true,
																						Computed: true,
																					},
																				},
																			},
																		},
																		"vm_reference": {
																			Type:     schema.TypeList,
																			Optional: true,
																			Computed: true,
																			Elem: &schema.Resource{
																				Schema: map[string]*schema.Schema{
																					"ext_id": {
																						Type:     schema.TypeString,
																						Optional: true,
																						Computed: true,
																					},
																				},
																			},
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
									"is_migration_in_progress": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"serial_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"iso_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"OTHER", "GUEST_TOOLS", "GUEST_CUSTOMIZATION"}, false),
						},
					},
				},
			},
			"nics": {
				Type:             schema.TypeList,
				Optional:         true,
				DiffSuppressFunc: keepInheritedWhenUnset("nics"),
				Elem:             nicsElemSchemaV2(),
			},
			"gpus": {
				Type:             schema.TypeList,
				Optional:         true,
				DiffSuppressFunc: keepInheritedWhenUnset("gpus"),
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"tenant_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"links": schemaForLinks(),
						"mode": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"PASSTHROUGH_GRAPHICS", "PASSTHROUGH_COMPUTE", "VIRTUAL"}, false),
						},
						"device_id": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"vendor": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"NVIDIA", "AMD", "INTEL"}, false),
						},
						// not present in api reference doc
						"pci_address": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"segment": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
									"bus": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
									"device": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
									"func": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"guest_driver_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"frame_buffer_size_bytes": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"num_virtual_display_heads": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"fraction": {
							Type:     schema.TypeInt,
							Computed: true,
						},
					},
				},
			},
			"serial_ports": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ext_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"is_connected": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"index": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"protection_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"PD_PROTECTED", "UNPROTECTED", "RULE_PROTECTED"}, false),
			},
			"protection_policy_state": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"policy": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ext_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"update_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}

	// v1: migrate deprecated NIC fields into new nic_* fields to avoid diffs after upgrade.
	r.SchemaVersion = 1
	r.StateUpgraders = []schema.StateUpgrader{
		{
			Type:    r.CoreConfigSchema().ImpliedType(),
			Upgrade: resourceNutanixVirtualMachineV2StateUpgradeV0,
			Version: 0,
		},
	}

	return r
}

func schemaForGuestCustomization() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		Computed: true,
		ForceNew: true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"config": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"sysprep": {
								Type:     schema.TypeList,
								Optional: true,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"install_type": {
											Type:         schema.TypeString,
											Optional:     true,
											Computed:     true,
											ValidateFunc: validation.StringInSlice([]string{"PREPARED", "FRESH"}, false),
										},
										"sysprep_script": {
											Type:     schema.TypeList,
											Optional: true,
											Computed: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													"unattend_xml": {
														Type:     schema.TypeList,
														Optional: true,
														Computed: true,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																// this value is required but not present in API reference
																// the create vm request fails if this is not provided or is empty
																"value": {
																	Type:     schema.TypeString,
																	Required: true,
																},
															},
														},
													},
													"custom_key_values": schemaForCustomKeyValuePairs(),
												},
											},
										},
									},
								},
							},
							"cloud_init": {
								Type:     schema.TypeList,
								Optional: true,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"datasource_type": {
											Type:     schema.TypeString,
											Optional: true,
											Default:  "CONFIG_DRIVE_V2",
										},
										"metadata": {
											Type:     schema.TypeString,
											Optional: true,
											Computed: true,
										},
										"cloud_init_script": {
											Type:     schema.TypeList,
											Optional: true,
											Computed: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													"user_data": {
														Type:     schema.TypeList,
														Optional: true,
														Computed: true,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																"value": {
																	Type:     schema.TypeString,
																	Optional: true,
																	Computed: true,
																},
															},
														},
													},
													"custom_key_values": schemaForCustomKeyValuePairs(),
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func ResourceNutanixVirtualMachineV2Create(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI
	VMConfigMap := resourceDataToMap(d, ResourceNutanixVirtualMachineV2().Schema)
	body := prepareVMConfigFromMap(VMConfigMap)
	var taskUUID *string
	var cloneSourceExtID string
	var warnings diag.Diagnostics
	aJSON, _ := json.MarshalIndent(body, "", " ")
	templateRef, vmRef, err := expandCreateFrom(d.Get("create_from"))
	if err != nil {
		return diag.FromErr(err)
	}
	if templateRef != nil || vmRef != nil {
		if err := checkCreateFromArguments(d.GetRawConfig()); err != nil {
			return diag.FromErr(err)
		}
	}
	if templateRef != nil {
		// Deploy the VM from the template
		var diags diag.Diagnostics
		taskUUID, diags = deployVMFromTemplate(ctx, conn, templateRef, body)
		if diags.HasError() {
			return diags
		}
		warnings = ignoredArgumentsWarning(d, "deployed from the template", templateOverridableArguments)
	} else if vmRef != nil {
		// Clone the source VM
		var diags diag.Diagnostics
		cloneSourceExtID = vmRef["ext_id"].(string)
		taskUUID, diags = cloneVMFromSource(ctx, conn, cloneSourceExtID, body)
		if diags.HasError() {
			return diags
		}
		warnings = ignoredArgumentsWarning(d, "cloned from the source VM", cloneOverridableArguments)
	} else {
		createVmRequest := import3.CreateVmRequest{
			Body: body,
		}
		log.Printf("[DEBUG] Vm Create Request Payload: %s", string(aJSON))
		resp, err := conn.VMAPIInstance.CreateVm(ctx, &createVmRequest)
		if err != nil {
			var errordata map[string]interface{}
			e := json.Unmarshal([]byte(err.Error()), &errordata)
			if e != nil {
				return diag.FromErr(e)
			}
			return diag.Errorf("error while creating Virtual Machines : %v", e)
		}

		TaskRef := resp.Data.GetValue().(import1.TaskReference)
		taskUUID = TaskRef.ExtId
	}

	taskconn := meta.(*conns.Client).PrismAPI
	// Wait for the task to complete
	stateConf := &resource.StateChangeConf{
		Pending: []string{"PENDING", "RUNNING", "QUEUED"},
		Target:  []string{"SUCCEEDED"},
		Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
		Timeout: d.Timeout(schema.TimeoutCreate),
	}

	if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
		return diag.Errorf("error waiting for virtual Machine (%s) to create: %s", utils.StringValue(taskUUID), errWaitTask)
	}

	// Get UUID from TASK API
	getTaskByIdRequest := import4.GetTaskByIdRequest{
		ExtId: utils.StringPtr(*taskUUID),
	}
	taskResp, err := taskconn.TaskRefAPI.GetTaskById(ctx, &getTaskByIdRequest)
	if err != nil {
		return diag.Errorf("error while fetching VM UUID : %v", err)
	}
	taskDetails := taskResp.Data.GetValue().(import2.Task)

	aJSON, _ = json.MarshalIndent(taskDetails, "", "  ")
	log.Printf("[DEBUG] Virtual Machine Create Task Details: %s", string(aJSON))

	uuid, err := common.ExtractEntityUUIDFromTask(taskDetails, utils.RelEntityTypeVM, "Virtual Machine")
	if cloneSourceExtID != "" {
		// A clone task also lists the source VM.
		uuid, err = clonedVMExtIDFromTask(taskDetails, cloneSourceExtID)
	}
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(utils.StringValue(uuid))

	powerState := d.Get("power_state").(string)

	switch powerState {
	case "ON":
		log.Printf("[DEBUG] Powering on the VM")
		diag := callForPowerOnVM(ctx, conn, d, meta)
		if diag.HasError() {
			return diag
		}
	case "OFF":
		log.Printf("[DEBUG] Powering off the VM")
		diag := callForPowerOffVM(ctx, conn, d, meta)
		if diag.HasError() {
			return diag
		}
	}

	// If power state is ON and NICs are configured, wait for IP address
	// Skip waiting if no NICs are configured since there won't be any IP address
	nics := d.Get("nics")
	hasNics := nics != nil && len(common.InterfaceToSlice(nics)) > 0
	if !hasNics && (templateRef != nil || vmRef != nil) && powerState == "ON" {
		// NICs can be inherited from the template or the source VM
		hasNics = vmHasNics(ctx, conn, utils.StringValue(uuid))
	}

	var waitForIPTimeout time.Duration
	if d.Get("power_state") == "ON" && hasNics {
		waitForIPTimeout = waitForIPDuration(ctx, d.Get("wait_for_ip_timeout").(int), time.Now())
	}
	if waitForIPTimeout > 0 {
		routable := d.Get("wait_for_ip_routable").(bool)
		// Wait for the VM to be available
		waitIPConf := &resource.StateChangeConf{
			Pending:    []string{"WAITING"},
			Target:     []string{"AVAILABLE"},
			Refresh:    waitForIPRefreshFunc(ctx, conn, utils.StringValue(uuid), routable),
			Timeout:    waitForIPTimeout,
			Delay:      delay,
			MinTimeout: delay,
		}
		vmIntentResponse, err := waitIPConf.WaitForStateContext(ctx)
		if err != nil {
			log.Printf("[WARN] could not get the IP for VM(%s): %s", utils.StringValue(uuid), err)
		} else {
			vm := vmIntentResponse.(*config.GetVmApiResponse)
			vmResp := vm.Data.GetValue().(config.Vm)

			if ipAddr := firstIPAddress(vmResp.Nics, routable); ipAddr != "" {
				d.SetConnInfo(map[string]string{
					"type": "ssh",
					"host": ipAddr,
				})
			}
		}
	}

	return append(warnings, ResourceNutanixVirtualMachineV2Read(ctx, d, meta)...)
}

func ResourceNutanixVirtualMachineV2Read(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	getVmByIdRequest := import3.GetVmByIdRequest{
		ExtId: utils.StringPtr(d.Id()),
	}
	resp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
	if err != nil {
		return diag.Errorf("error while fetching vm : %v", err)
	}

	getResp := resp.Data.GetValue().(config.Vm)
	setVMConfig(d, getResp)
	if err := setWaitForIPDefaultsIfUnset(d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// setWaitForIPDefaultsIfUnset stores the wait_for_ip_* defaults in state when
// they are missing from it: state written by a provider version without these
// arguments, or an imported VM. Without this, the next plan shows an in-place
// update setting them. It only acts on a refresh (no raw config): during
// create or update the planned values are already in d.
func setWaitForIPDefaultsIfUnset(d *schema.ResourceData) error {
	if !d.GetRawConfig().IsNull() {
		return nil
	}
	rawState := d.GetRawState()
	if rawState.IsNull() || !rawState.IsKnown() {
		return nil
	}
	defaults := map[string]interface{}{
		"wait_for_ip_timeout":  defaultWaitForIPTimeoutMinutes,
		"wait_for_ip_routable": defaultWaitForIPRoutable,
	}
	for name, value := range defaults {
		if !rawState.Type().HasAttribute(name) || !rawState.GetAttr(name).IsNull() {
			continue
		}
		if err := d.Set(name, value); err != nil {
			return fmt.Errorf("error setting %s: %w", name, err)
		}
	}
	return nil
}

func ResourceNutanixVirtualMachineV2Update(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI

	// Power Off of VM is required for specific VM update operations.
	isCpuHotplugEnabled := d.Get("is_cpu_hotplug_enabled").(bool)
	if checkForHotPlugChanges(d) || (!isCpuHotplugEnabled && d.HasChange("num_sockets")) || checkMemoryAndSocketsDecreased(d) {
		if !isVMPowerOff(ctx, d, conn) {
			log.Printf("[DEBUG] callingForPowerOffVM func")
			callForPowerOffVM(ctx, conn, d, meta)
		}
	}

	getVmByIdRequest := import3.GetVmByIdRequest{
		ExtId: utils.StringPtr(d.Id()),
	}
	updatedVMResp, _ := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)

	respVM := updatedVMResp.Data.GetValue().(config.Vm)

	updateSpec := respVM

	checkForUpdateParams := false

	if d.HasChange("name") {
		updateSpec.Name = utils.StringPtr(d.Get("name").(string))
		checkForUpdateParams = true
	}
	if d.HasChange("description") {
		updateSpec.Description = utils.StringPtr(d.Get("description").(string))
		checkForUpdateParams = true
	}
	if d.HasChange("source") {
		updateSpec.Source = expandVMSourceReference(d.Get("source"))
		checkForUpdateParams = true
	}
	if d.HasChange("num_sockets") {
		updateSpec.NumSockets = utils.IntPtr(d.Get("num_sockets").(int))
		checkForUpdateParams = true
	}
	if d.HasChange("num_cores_per_socket") {
		updateSpec.NumCoresPerSocket = utils.IntPtr(d.Get("num_cores_per_socket").(int))
		checkForUpdateParams = true
	}
	if d.HasChange("num_threads_per_core") {
		updateSpec.NumThreadsPerCore = utils.IntPtr(d.Get("num_threads_per_core").(int))
		checkForUpdateParams = true
	}
	if d.HasChange("num_numa_nodes") {
		updateSpec.NumNumaNodes = utils.IntPtr(d.Get("num_numa_nodes").(int))
		checkForUpdateParams = true
	}
	if d.HasChange("memory_size_bytes") {
		updateSpec.MemorySizeBytes = utils.Int64Ptr(int64(d.Get("memory_size_bytes").(int)))
		checkForUpdateParams = true
	}
	if d.HasChange("is_vcpu_hard_pinning_enabled") {
		updateSpec.IsVcpuHardPinningEnabled = utils.BoolPtr(d.Get("is_vcpu_hard_pinning_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("is_cpu_passthrough_enabled") {
		updateSpec.IsCpuPassthroughEnabled = utils.BoolPtr(d.Get("is_cpu_passthrough_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("enabled_cpu_features") {
		updateSpec.EnabledCpuFeatures = expandCPUFeature(d.Get("enabled_cpu_features").([]interface{}))
		checkForUpdateParams = true
	}
	if d.HasChange("is_memory_overcommit_enabled") {
		updateSpec.IsMemoryOvercommitEnabled = utils.BoolPtr(d.Get("is_memory_overcommit_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("is_gpu_console_enabled") {
		updateSpec.IsGpuConsoleEnabled = utils.BoolPtr(d.Get("is_gpu_console_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("is_cpu_hotplug_enabled") {
		updateSpec.IsCpuHotplugEnabled = utils.BoolPtr(d.Get("is_cpu_hotplug_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("is_scsi_controller_enabled") {
		updateSpec.IsScsiControllerEnabled = utils.BoolPtr(d.Get("is_scsi_controller_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("generation_uuid") {
		updateSpec.GenerationUuid = utils.StringPtr(d.Get("generation_uuid").(string))
		checkForUpdateParams = true
	}
	if d.HasChange("bios_uuid") {
		updateSpec.BiosUuid = utils.StringPtr(d.Get("bios_uuid").(string))
		checkForUpdateParams = true
	}
	if d.HasChange("ownership_info") {
		updateSpec.OwnershipInfo = expandOwnershipInfo(d.Get("ownership_info"))
		checkForUpdateParams = true
	}
	if d.HasChange("host") {
		updateSpec.Host = expandHostReference(d.Get("host"))
		checkForUpdateParams = true
	}
	if d.HasChange("cluster") {
		updateSpec.Cluster = expandClusterReference(d.Get("cluster"))
		checkForUpdateParams = true
	}
	if d.HasChange("guest_customization") {
		updateSpec.GuestCustomization = expandTemplateGuestCustomizationParams(d.Get("guest_customization"))
		checkForUpdateParams = true
	}
	if d.HasChange("hardware_clock_timezone") {
		updateSpec.HardwareClockTimezone = utils.StringPtr(d.Get("hardware_clock_timezone").(string))
		checkForUpdateParams = true
	}
	if d.HasChange("is_branding_enabled") {
		updateSpec.IsBrandingEnabled = utils.BoolPtr(d.Get("is_branding_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("boot_config") {
		updateSpec.BootConfig = expandOneOfVMBootConfig(d.Get("boot_config"))
		checkForUpdateParams = true
	}
	if d.HasChange("is_vga_console_enabled") {
		updateSpec.IsVgaConsoleEnabled = utils.BoolPtr(d.Get("is_vga_console_enabled").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("machine_type") {
		updateSpec.MachineType = common.ExpandEnum[config.MachineType](d.Get("machine_type").(string))
		checkForUpdateParams = true
	}
	if d.HasChange("vtpm_config") {
		updateSpec.VtpmConfig = expandVtpmConfig(d.Get("vtpm_config"))
		checkForUpdateParams = true
	}
	if d.HasChange("is_agent_vm") {
		updateSpec.IsAgentVm = utils.BoolPtr(d.Get("is_agent_vm").(bool))
		checkForUpdateParams = true
	}
	if d.HasChange("apc_config") {
		updateSpec.ApcConfig = expandApcConfig(d.Get("apc_config"))
		checkForUpdateParams = true
	}
	if d.HasChange("storage_config") {
		updateSpec.StorageConfig = expandADSFVmStorageConfig(d.Get("storage_config"))
		checkForUpdateParams = true
	}
	if d.HasChange("protection_type") {
		updateSpec.ProtectionType = common.ExpandEnum[config.ProtectionType](d.Get("protection_type").(string))
		checkForUpdateParams = true
	}
	if d.HasChange("protection_policy_state") {
		updateSpec.ProtectionPolicyState = expandProtectionPolicyState(d.Get("protection_policy_state"))
		checkForUpdateParams = true
	}
	if d.HasChange("guest_tools") {
		updateSpec.GuestTools = expandGuestTools(d.Get("guest_tools"))
		checkForUpdateParams = true
	}

	if checkForUpdateParams {
		aJSON, _ := json.MarshalIndent(updateSpec, "", "  ")
		log.Printf("[DEBUG] vm update spec: %s", string(aJSON))

		updateVmByIdRequest := import3.UpdateVmByIdRequest{
			ExtId: utils.StringPtr(d.Id()),
			Body:  &updateSpec,
		}
		readResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return diag.Errorf("error while reading vm for update: %v", err)
		}
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readResp, conn)
		updateResp, err := conn.VMAPIInstance.UpdateVmById(ctx, &updateVmByIdRequest, args)
		if err != nil {
			return diag.Errorf("error while updating Virtual Machines : %v", err)
		}

		TaskRef := updateResp.Data.GetValue().(import1.TaskReference)
		taskUUID := TaskRef.ExtId

		taskconn := meta.(*conns.Client).PrismAPI
		// Wait for the task to complete
		stateConf := &resource.StateChangeConf{
			Pending: []string{"PENDING", "RUNNING", "QUEUED"},
			Target:  []string{"SUCCEEDED"},
			Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
			Timeout: d.Timeout(schema.TimeoutUpdate),
		}

		if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
			return diag.Errorf("error waiting for virtual machine (%s) to update: %s", utils.StringValue(taskUUID), errWaitTask)
		}
	}

	// now calling different APIs to update the VM

	if d.HasChange("disks") {
		oldDisk, newDisk := d.GetChange("disks")
		newAddedDisk, oldDeletedDisk, updatedDisk := diffConfig(oldDisk.([]interface{}), newDisk.([]interface{}))

		expandDiskFn := func(disks []interface{}) []config.Disk { return expandDisk(disks, nil) }
		if err := ApplyDiskDeletions(ctx, d, meta, conn, d.Id(), oldDeletedDisk, expandDiskFn); err != nil {
			return err
		}
		if err := ApplyDiskUpdates(ctx, d, meta, conn, d.Id(), updatedDisk, expandDiskFn); err != nil {
			return err
		}
		if err := ApplyDiskAdditions(ctx, d, meta, conn, d.Id(), newAddedDisk, expandDiskFn); err != nil {
			return err
		}
	}

	if d.HasChange("nics") {
		oldNic, newNic := d.GetChange("nics")
		aJSON, _ := json.MarshalIndent(common.InterfaceToSlice(oldNic), "", "  ")
		log.Println("[DEBUG] oldNic raw config:", string(aJSON))
		aJSON, _ = json.MarshalIndent(common.InterfaceToSlice(newNic), "", "  ")
		log.Println("[DEBUG] newNic raw config:", string(aJSON))
		newAddedNic, oldDeletedNic, updatedNic := diffConfig(common.InterfaceToSlice(oldNic), common.InterfaceToSlice(newNic))

		aJSON, _ = json.MarshalIndent(newAddedNic, "", "  ")
		log.Println("[DEBUG] newAddedNic diff config:", string(aJSON))
		aJSON, _ = json.MarshalIndent(oldDeletedNic, "", "  ")
		log.Println("[DEBUG] oldDeletedNic diff config:", string(aJSON))
		aJSON, _ = json.MarshalIndent(updatedNic, "", "  ")
		log.Println("[DEBUG] updatedNic diff config:", string(aJSON))

		if len(oldDeletedNic) > 0 {
			for _, nic := range oldDeletedNic {
				nicInput := expandNic([]interface{}{nic}, nil, "")[0]

				nicExtID := nicInput.ExtId

				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)
				deleteNicByIdRequest := import3.DeleteNicByIdRequest{
					VmExtId: utils.StringPtr(d.Id()),
					ExtId:   nicExtID,
				}
				resp, err := conn.VMAPIInstance.DeleteNicById(ctx, &deleteNicByIdRequest, args)
				if err != nil {
					return diag.Errorf("error while deleting nic : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutDelete),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for nic (%s) to be deleted: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
		if len(updatedNic) > 0 {
			newNicList := common.InterfaceToSlice(newNic)
			for _, nic := range updatedNic {
				nicMap, _ := nic.(map[string]interface{})
				extID, _ := nicMap["ext_id"].(string)
				nicIndex := -1
				for i, n := range newNicList {
					if m, ok := n.(map[string]interface{}); ok {
						if e, _ := m["ext_id"].(string); e == extID {
							nicIndex = i
							break
						}
					}
				}
				basePath := ""
				if nicIndex >= 0 {
					basePath = "nics." + strconv.Itoa(nicIndex)
				}
				nicInput := expandNic([]interface{}{nic}, d, basePath)[0]

				nicExtID := nicInput.ExtId
				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)

				log.Printf("[DEBUG] updating nic: %+v", *nicExtID)
				aJSON, _ := json.MarshalIndent(nicInput, "", "  ")
				log.Printf("[DEBUG] update nic payload: %s", string(aJSON))

				updateNicByIdRequest := import3.UpdateNicByIdRequest{
					VmExtId: utils.StringPtr(d.Id()),
					ExtId:   nicExtID,
					Body:    &nicInput,
				}
				resp, err := conn.VMAPIInstance.UpdateNicById(ctx, &updateNicByIdRequest, args)
				if err != nil {
					return diag.Errorf("error while updating Nic : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutUpdate),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for nic (%s) to be updated: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
		if len(newAddedNic) > 0 {
			for _, nic := range newAddedNic {
				nicInput := expandNic([]interface{}{nic}, nil, "")[0]
				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)
				createNicRequest := import3.CreateNicRequest{
					VmExtId: utils.StringPtr(d.Id()),
					Body:    &nicInput,
				}
				resp, err := conn.VMAPIInstance.CreateNic(ctx, &createNicRequest, args)
				if err != nil {
					return diag.Errorf("error while creating NIC : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutCreate),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for NIC (%s) to add: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
	}

	if d.HasChange("cd_roms") {
		oldCdRom, newCdRom := d.GetChange("cd_roms")
		newAddedCdRom, oldDeletedCdRom, _ := diffConfig(oldCdRom.([]interface{}), newCdRom.([]interface{}))
		if len(newAddedCdRom) > 0 {
			for _, cdrom := range newAddedCdRom {
				cdromInput := expandCdRom([]interface{}{cdrom})[0]

				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)
				createCdRomRequest := import3.CreateCdRomRequest{
					VmExtId: utils.StringPtr(d.Id()),
					Body:    &cdromInput,
				}
				resp, err := conn.VMAPIInstance.CreateCdRom(ctx, &createCdRomRequest, args)
				if err != nil {
					return diag.Errorf("error while creating CdRom : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutCreate),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for CdRom (%s) to add: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}

		if len(oldDeletedCdRom) > 0 {
			for _, cdrom := range oldDeletedCdRom {
				cdromInput := expandCdRom([]interface{}{cdrom})[0]

				cdromExtID := cdromInput.ExtId

				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)
				deleteCdRomByIdRequest := import3.DeleteCdRomByIdRequest{
					VmExtId: utils.StringPtr(d.Id()),
					ExtId:   cdromExtID,
				}
				resp, err := conn.VMAPIInstance.DeleteCdRomById(ctx, &deleteCdRomByIdRequest, args)
				if err != nil {
					return diag.Errorf("error while deleting cdrom : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutDelete),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for cdrom (%s) to be deleted: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
	}

	if d.HasChange("serial_ports") {
		oldSerialPorts, newSerialPorts := d.GetChange("serial_ports")
		newAddedSerialPorts, oldDeletedSerialPorts, updatedSerialPorts := diffConfig(oldSerialPorts.([]interface{}), newSerialPorts.([]interface{}))

		if len(oldDeletedSerialPorts) > 0 {
			for _, serialPort := range oldDeletedSerialPorts {
				serialPortInput := expandSerialPort([]interface{}{serialPort})[0]

				serialPortExtID := serialPortInput.ExtId
				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)

				deleteSerialPortByIdRequest := import3.DeleteSerialPortByIdRequest{
					VmExtId: utils.StringPtr(d.Id()),
					ExtId:   serialPortExtID,
				}
				resp, err := conn.VMAPIInstance.DeleteSerialPortById(ctx, &deleteSerialPortByIdRequest, args)
				if err != nil {
					return diag.Errorf("error while deleting serial port : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutDelete),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for serial port (%s) to delete: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
		if len(updatedSerialPorts) > 0 {
			for _, serialPort := range updatedSerialPorts {
				serialPortInput := expandSerialPort([]interface{}{serialPort})[0]

				portExtTD := serialPortInput.ExtId
				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)

				updateSerialPortByIdRequest := import3.UpdateSerialPortByIdRequest{
					VmExtId: utils.StringPtr(d.Id()),
					ExtId:   portExtTD,
					Body:    &serialPortInput,
				}
				resp, err := conn.VMAPIInstance.UpdateSerialPortById(ctx, &updateSerialPortByIdRequest, args)
				if err != nil {
					return diag.Errorf("error while updating serial port : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutUpdate),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for seial port (%s) to be updated: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
		if len(newAddedSerialPorts) > 0 {
			for _, serialPort := range newAddedSerialPorts {
				serialPortInput := expandSerialPort([]interface{}{serialPort})[0]

				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)

				createSerialPortRequest := import3.CreateSerialPortRequest{
					VmExtId: utils.StringPtr(d.Id()),
					Body:    &serialPortInput,
				}
				resp, err := conn.VMAPIInstance.CreateSerialPort(ctx, &createSerialPortRequest, args)
				if err != nil {
					return diag.Errorf("error while creating SerialPort : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutCreate),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for SerialPort (%s) to add: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
	}

	if d.HasChange("gpus") {
		oldGpus, newGpus := d.GetChange("gpus")
		newAddedGpus, oldDeletedGpus, _ := diffConfig(oldGpus.([]interface{}), newGpus.([]interface{}))

		if len(newAddedGpus) > 0 {
			for _, gpu := range newAddedGpus {
				gpuInput := expandGpu([]interface{}{gpu})[0]
				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)

				createGpuRequest := import3.CreateGpuRequest{
					VmExtId: utils.StringPtr(d.Id()),
					Body:    &gpuInput,
				}
				resp, err := conn.VMAPIInstance.CreateGpu(ctx, &createGpuRequest, args)
				if err != nil {
					return diag.Errorf("error while creating Gpu : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutCreate),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for Gpu (%s) to add: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}

		if len(oldDeletedGpus) > 0 {
			for _, gpu := range oldDeletedGpus {
				gpuInput := expandGpu([]interface{}{gpu})[0]

				gpuExtID := gpuInput.ExtId
				getVmByIdRequest := import3.GetVmByIdRequest{
					ExtId: utils.StringPtr(d.Id()),
				}
				ReadVMResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
				if err != nil {
					return diag.Errorf("error while fetching vm : %v", err)
				}

				// // Extract E-Tag Header
				args := make(map[string]interface{})
				args["If-Match"] = getEtagHeader(ReadVMResp, conn)

				deleteGpuByIdRequest := import3.DeleteGpuByIdRequest{
					VmExtId: utils.StringPtr(d.Id()),
					ExtId:   gpuExtID,
				}
				resp, err := conn.VMAPIInstance.DeleteGpuById(ctx, &deleteGpuByIdRequest, args)
				if err != nil {
					return diag.Errorf("error while deleting gpu : %v", err)
				}
				TaskRef := resp.Data.GetValue().(import1.TaskReference)
				taskUUID := TaskRef.ExtId

				taskconn := meta.(*conns.Client).PrismAPI
				// Wait for the task to complete
				stateConf := &resource.StateChangeConf{
					Pending: []string{"PENDING", "RUNNING", "QUEUED"},
					Target:  []string{"SUCCEEDED"},
					Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
					Timeout: d.Timeout(schema.TimeoutDelete),
				}

				if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
					return diag.Errorf("error waiting for gpu (%s) to be deleted: %s", utils.StringValue(taskUUID), errWaitTask)
				}
			}
		}
	}

	if d.HasChange("categories") {
		oldCategories, newCategories := d.GetChange("categories")
		oldCategoriesList := common.InterfaceToSlice(oldCategories)
		newCategoriesList := common.InterfaceToSlice(newCategories)
		newAddedCategories, oldDeletedCategories, _ := diffConfig(oldCategoriesList, newCategoriesList)

		if len(oldDeletedCategories) > 0 {
			body := config.DisassociateVmCategoriesParams{}

			body.Categories = expandCategoryReference(oldDeletedCategories)

			getVmByIdRequest := import3.GetVmByIdRequest{
				ExtId: utils.StringPtr(d.Id()),
			}
			readResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
			if err != nil {
				return diag.Errorf("error while reading vm : %v", err)
			}
			// Extract E-Tag Header
			args := make(map[string]interface{})
			args["If-Match"] = getEtagHeader(readResp, conn)

			disassociateCategoriesRequest := import3.DisassociateCategoriesRequest{
				ExtId: utils.StringPtr(d.Id()),
				Body:  &body,
			}
			resp, err := conn.VMAPIInstance.DisassociateCategories(ctx, &disassociateCategoriesRequest, args)
			if err != nil {
				return diag.Errorf("error while diassociate categories : %v", err)
			}

			TaskRef := resp.Data.GetValue().(import1.TaskReference)
			taskUUID := TaskRef.ExtId

			taskconn := meta.(*conns.Client).PrismAPI
			// Wait for the task to complete
			stateConf := &resource.StateChangeConf{
				Pending: []string{"PENDING", "RUNNING", "QUEUED"},
				Target:  []string{"SUCCEEDED"},
				Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
				Timeout: d.Timeout(schema.TimeoutDelete),
			}

			if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
				return diag.Errorf("error waiting for categories (%s) to diassociate: %s", utils.StringValue(taskUUID), errWaitTask)
			}
		}

		if len(newAddedCategories) > 0 {
			body := config.AssociateVmCategoriesParams{}

			body.Categories = expandCategoryReference(newAddedCategories)

			getVmByIdRequest := import3.GetVmByIdRequest{
				ExtId: utils.StringPtr(d.Id()),
			}
			readResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
			if err != nil {
				return diag.Errorf("error while reading vm : %v", err)
			}
			// Extract E-Tag Header
			args := make(map[string]interface{})
			args["If-Match"] = getEtagHeader(readResp, conn)
			associateCategoriesRequest := import3.AssociateCategoriesRequest{
				ExtId: utils.StringPtr(d.Id()),
				Body:  &body,
			}
			resp, err := conn.VMAPIInstance.AssociateCategories(ctx, &associateCategoriesRequest, args)
			if err != nil {
				return diag.Errorf("error while associating categories : %v", err)
			}

			TaskRef := resp.Data.GetValue().(import1.TaskReference)
			taskUUID := TaskRef.ExtId

			taskconn := meta.(*conns.Client).PrismAPI
			// Wait for the task to complete
			stateConf := &resource.StateChangeConf{
				Pending: []string{"PENDING", "RUNNING", "QUEUED"},
				Target:  []string{"SUCCEEDED"},
				Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
				Timeout: d.Timeout(schema.TimeoutCreate),
			}

			if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
				return diag.Errorf("error waiting for categories (%s) to attach: %s", utils.StringValue(taskUUID), errWaitTask)
			}
		}
	}

	// call for power on VM after updating
	if checkForHotPlugChanges(d) || (!isCpuHotplugEnabled && d.HasChange("num_sockets")) || checkMemoryAndSocketsDecreased(d) {
		if power, ok := d.GetOk("power_state"); ok {
			if power == "ON" {
				callForPowerOnVM(ctx, conn, d, meta)
			}
		}
	}

	if d.HasChange("power_state") {
		if power, ok := d.GetOk("power_state"); ok {
			log.Printf("[DEBUG] Power state change detected: %s", power)
			if power == "ON" {
				log.Printf("[DEBUG] Powering on the VM")
				diag := callForPowerOnVM(ctx, conn, d, meta)
				if diag.HasError() {
					return diag
				}
			} else {
				log.Printf("[DEBUG] Powering off the VM")
				diag := callForPowerOffVM(ctx, conn, d, meta)
				if diag.HasError() {
					return diag
				}
			}
		}
	}

	return ResourceNutanixVirtualMachineV2Read(ctx, d, meta)
}

func ResourceNutanixVirtualMachineV2Delete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	conn := meta.(*conns.Client).VmmAPI
	taskconn := meta.(*conns.Client).PrismAPI
	vmExtID := d.Id()

	// Delete is async. After NGT uninstall (or other guest-tools ops), the VM ETag can
	// change between GET and task execution, causing If-Match / VM_ETAG_MISMATCH.
	// Re-fetch the latest ETag and retry.
	const maxAttempts = 5
	var taskUUID *string
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		getVmByIdRequest := import3.GetVmByIdRequest{
			ExtId: utils.StringPtr(vmExtID),
		}
		readResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			if isVmmNotFoundErr(err) {
				log.Printf("[DEBUG] VM %s already gone before delete; treating as success", vmExtID)
				return nil
			}
			return diag.Errorf("error while reading vm : %v", err)
		}
		args := make(map[string]interface{})
		args["If-Match"] = getEtagHeader(readResp, conn)

		deleteVmByIdRequest := import3.DeleteVmByIdRequest{
			ExtId: utils.StringPtr(vmExtID),
		}
		resp, err := conn.VMAPIInstance.DeleteVmById(ctx, &deleteVmByIdRequest, args)
		if err != nil {
			if isVmmNotFoundErr(err) {
				log.Printf("[DEBUG] VM %s already gone on delete request; treating as success", vmExtID)
				return nil
			}
			if attempt < maxAttempts && isVmmEtagMismatchErr(err) {
				log.Printf("[DEBUG] VM delete rejected due to ETag mismatch (attempt %d/%d). Retrying with refreshed ETag. error: %s",
					attempt, maxAttempts, err)
				time.Sleep(2 * time.Second)
				continue
			}
			return diag.Errorf("error while deleting vm : %v", err)
		}
		TaskRef := resp.Data.GetValue().(import1.TaskReference)
		taskUUID = TaskRef.ExtId

		stateConf := &resource.StateChangeConf{
			Pending: []string{"PENDING", "RUNNING", "QUEUED"},
			Target:  []string{"SUCCEEDED"},
			Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, taskconn, utils.StringValue(taskUUID)),
			Timeout: d.Timeout(schema.TimeoutDelete),
		}

		if _, errWaitTask := stateConf.WaitForStateContext(ctx); errWaitTask != nil {
			if isVmmNotFoundErr(errWaitTask) {
				log.Printf("[DEBUG] VM %s already gone during delete task %s; treating as success",
					vmExtID, utils.StringValue(taskUUID))
				return nil
			}
			if attempt < maxAttempts && isVmmEtagMismatchErr(errWaitTask) {
				log.Printf("[DEBUG] VM delete failed due to ETag mismatch (attempt %d/%d). Retrying with refreshed ETag. Task UUID: %s, error: %s",
					attempt, maxAttempts, utils.StringValue(taskUUID), errWaitTask)
				time.Sleep(2 * time.Second)
				continue
			}
			return diag.Errorf("error waiting for vm (%s) to delete: %s", utils.StringValue(taskUUID), errWaitTask)
		}
		break
	}
	return nil
}

func expandAvailabilityZoneReference(zone interface{}) *config.AvailabilityZoneReference {
	zoneList, ok := zone.([]interface{})
	if !ok || len(zoneList) == 0 {
		return nil // or handle error accordingly
	}

	zoneRef, ok := zoneList[0].(map[string]interface{})
	if !ok {
		return nil // or handle error accordingly
	}

	return &config.AvailabilityZoneReference{
		ExtId: utils.StringPtr(zoneRef["ext_id"].(string)),
	}
}

func expandVMSourceReference(pr interface{}) *config.VmSourceReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		srcRef := &config.VmSourceReference{}
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		if entity, ok := val["entity_type"]; ok {
			const two, three = 2, 3
			subMap := map[string]interface{}{
				"VM":                two,
				"VM_RECOVERY_POINT": three,
			}
			pVal := subMap[entity.(string)]
			p := config.VmSourceReferenceEntityType(pVal.(int))
			srcRef.EntityType = &p
		}
		return srcRef
	}
	return nil
}

func expandCPUFeature(pr []interface{}) []config.CpuFeature {
	if len(pr) > 0 {
		feats := make([]config.CpuFeature, len(pr))
		const two = 2
		for k, v := range pr {
			subMap := map[string]interface{}{
				"HARDWARE_VIRTUALIZATION": two,
			}
			pVal := subMap[v.(string)]
			p := config.CpuFeature(pVal.(int))
			feats[k] = p
		}
		return feats
	}
	return nil
}

func expandCategoryReference(pr []interface{}) []config.CategoryReference {
	if len(pr) > 0 {
		catsRef := make([]config.CategoryReference, len(pr))

		for k, v := range pr {
			cats := config.CategoryReference{}
			val := v.(map[string]interface{})

			if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
				cats.ExtId = utils.StringPtr(extID.(string))
			}
			catsRef[k] = cats
		}
		return catsRef
	}
	return nil
}

func expandOwnershipInfo(pr interface{}) *config.OwnershipInfo {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		ownerInfo := &config.OwnershipInfo{}

		if owner, ok := val["owner"]; ok {
			ownerInfo.Owner = expandOwnerReference(owner)
		}
		return ownerInfo
	}
	return nil
}

func expandOwnerReference(pr interface{}) *config.OwnerReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		ownerRef := &config.OwnerReference{}

		if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
			ownerRef.ExtId = utils.StringPtr(extID.(string))
		}
		return ownerRef
	}
	return nil
}

func expandHostReference(pr interface{}) *config.HostReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		ownerRef := &config.HostReference{}

		if extID, ok := val["ext_id"]; ok {
			ownerRef.ExtId = utils.StringPtr(extID.(string))
		}
		return ownerRef
	}
	return nil
}

func expandClusterReference(pr interface{}) *config.ClusterReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		ownerRef := &config.ClusterReference{}

		if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
			ownerRef.ExtId = utils.StringPtr(extID.(string))
		}
		return ownerRef
	}
	return nil
}

func expandGuestTools(pr interface{}) *config.GuestTools {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		tools := &config.GuestTools{}

		if isEnabled, ok := val["is_enabled"]; ok {
			tools.IsEnabled = utils.BoolPtr(isEnabled.(bool))
		}
		if capabilities, ok := val["capabilities"]; ok && len(capabilities.([]interface{})) > 0 {
			feats := make([]config.NgtCapability, len(capabilities.([]interface{})))

			for k, v := range capabilities.([]interface{}) {
				const two, three = 2, 3
				subMap := map[string]interface{}{
					"SELF_SERVICE_RESTORE": two,
					"VSS_SNAPSHOT":         three,
				}
				if subMap[v.(string)] == nil {
					return nil
				}
				pVal := subMap[v.(string)]
				p := config.NgtCapability(pVal.(int))
				feats[k] = p
			}
			tools.Capabilities = feats
		}
		return tools
	}
	return nil
}

func expandOneOfVMBootConfig(pr interface{}) *config.OneOfVmBootConfig {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		vmBootConfig := &config.OneOfVmBootConfig{}

		if legacy, ok := val["legacy_boot"]; ok && len(legacy.([]interface{})) > 0 {
			legacyBootInput := config.NewLegacyBoot()

			prI := legacy.([]interface{})
			val := prI[0].(map[string]interface{})

			if bootDevice, ok := val["boot_device"]; ok && len(bootDevice.([]interface{})) > 0 {
				legacyBootInput.BootDevice = expandOneOfLegacyBootBootDevice(bootDevice)
			}
			if bootOrder, ok := val["boot_order"]; ok && len(bootOrder.([]interface{})) > 0 {
				bootOrderLen := len(bootOrder.([]interface{}))
				orders := make([]config.BootDeviceType, bootOrderLen)

				for k, v := range bootOrder.([]interface{}) {
					const two, three, four = 2, 3, 4
					subMap := map[string]interface{}{
						"CDROM":   two,
						"DISK":    three,
						"NETWORK": four,
					}
					pVal := subMap[v.(string)]
					p := config.BootDeviceType(pVal.(int))
					orders[k] = p
				}
				legacyBootInput.BootOrder = orders
			}
			vmBootConfig.SetValue(*legacyBootInput)
		}
		if uefi, ok := val["uefi_boot"]; ok && len(uefi.([]interface{})) > 0 {
			uefiBootInput := config.NewUefiBoot()

			prI := uefi.([]interface{})
			val := prI[0].(map[string]interface{})

			if secureBootEnabled, ok := val["is_secure_boot_enabled"]; ok {
				uefiBootInput.IsSecureBootEnabled = utils.BoolPtr(secureBootEnabled.(bool))
			}
			if nvram, ok := val["nvram_device"]; ok && len(nvram.([]interface{})) > 0 {
				uefiBootInput.NvramDevice = expandNvramDevice(nvram)
			}
			if bootDevice, ok := val["boot_device"]; ok && len(bootDevice.([]interface{})) > 0 {
				uefiBootInput.BootDevice = expandOneOfUefiBootBootDevice(bootDevice)
			}
			if bootOrder, ok := val["boot_order"]; ok && len(bootOrder.([]interface{})) > 0 {
				bootOrderLen := len(bootOrder.([]interface{}))
				orders := make([]config.BootDeviceType, bootOrderLen)

				for k, v := range bootOrder.([]interface{}) {
					const two, three, four = 2, 3, 4
					subMap := map[string]interface{}{
						"CDROM":   two,
						"DISK":    three,
						"NETWORK": four,
					}
					pVal := subMap[v.(string)]
					p := config.BootDeviceType(pVal.(int))
					orders[k] = p
				}
				uefiBootInput.BootOrder = orders
			}
			vmBootConfig.SetValue(*uefiBootInput)
		}
		return vmBootConfig
	}
	return nil
}

func expandOneOfUefiBootBootDevice(bootDevice interface{}) *config.OneOfUefiBootBootDevice {
	if bootDevice != nil && len(bootDevice.([]interface{})) > 0 {
		prI := bootDevice.([]interface{})
		val := prI[0].(map[string]interface{})
		BootDevice := &config.OneOfUefiBootBootDevice{}
		if bootDisk, ok := val["boot_device_disk"]; ok && len(bootDisk.([]interface{})) > 0 {
			brI := bootDisk.([]interface{})
			bootVal := brI[0].(map[string]interface{})

			diskOut := config.NewBootDeviceDisk()
			if diskAddress, ok := bootVal["disk_address"]; ok && len(diskAddress.([]interface{})) > 0 {
				daI := diskAddress.([]interface{})
				diskVal := daI[0].(map[string]interface{})
				diskAddOut := config.NewDiskAddress()
				if busType, ok := diskVal["bus_type"]; ok {
					const two, three, four, five, six = 2, 3, 4, 5, 6
					subMap := map[string]interface{}{
						"SCSI":  two,
						"IDE":   three,
						"PCI":   four,
						"SATA":  five,
						"SPAPR": six,
					}
					pVal := subMap[busType.(string)]
					p := config.DiskBusType(pVal.(int))
					diskAddOut.BusType = &p
				}
				if index, ok := diskVal["index"]; ok {
					diskAddOut.Index = utils.IntPtr(index.(int))
				}
				diskOut.DiskAddress = diskAddOut
			}
			BootDevice.SetValue(*diskOut)
		}
		if bootNic, ok := val["boot_device_nic"]; ok && len(bootNic.([]interface{})) > 0 {
			brI := bootNic.([]interface{})
			bootVal := brI[0].(map[string]interface{})

			diskNicOut := config.NewBootDeviceNic()

			if mac, ok := bootVal["mac_address"]; ok {
				diskNicOut.MacAddress = utils.StringPtr(mac.(string))
			}
			BootDevice.SetValue(*diskNicOut)
		}
		return BootDevice
	}
	return nil
}

func expandOneOfLegacyBootBootDevice(pr interface{}) *config.OneOfLegacyBootBootDevice {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		BootDevice := &config.OneOfLegacyBootBootDevice{}
		if bootDisk, ok := val["boot_device_disk"]; ok && len(bootDisk.([]interface{})) > 0 {
			brI := bootDisk.([]interface{})
			bootVal := brI[0].(map[string]interface{})

			diskOut := config.NewBootDeviceDisk()
			if diskAddress, ok := bootVal["disk_address"]; ok && len(diskAddress.([]interface{})) > 0 {
				daI := diskAddress.([]interface{})
				diskVal := daI[0].(map[string]interface{})
				diskAddOut := config.NewDiskAddress()
				if busType, ok := diskVal["bus_type"]; ok {
					const two, three, four, five, six = 2, 3, 4, 5, 6
					subMap := map[string]interface{}{
						"SCSI":  two,
						"IDE":   three,
						"PCI":   four,
						"SATA":  five,
						"SPAPR": six,
					}
					pVal := subMap[busType.(string)]
					p := config.DiskBusType(pVal.(int))
					diskAddOut.BusType = &p
				}
				if index, ok := diskVal["index"]; ok {
					diskAddOut.Index = utils.IntPtr(index.(int))
				}
				diskOut.DiskAddress = diskAddOut
			}
			BootDevice.SetValue(*diskOut)
		}
		if bootNic, ok := val["boot_device_nic"]; ok && len(bootNic.([]interface{})) > 0 {
			brI := bootNic.([]interface{})
			bootVal := brI[0].(map[string]interface{})

			diskNicOut := config.NewBootDeviceNic()

			if mac, ok := bootVal["mac_address"]; ok {
				diskNicOut.MacAddress = utils.StringPtr(mac.(string))
			}
			BootDevice.SetValue(*diskNicOut)
		}
		return BootDevice
	}
	return nil
}

func expandNvramDevice(pr interface{}) *config.NvramDevice {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		nvramOut := &config.NvramDevice{}

		if backingStorageInfo, ok := val["backing_storage_info"]; ok {
			nvramOut.BackingStorageInfo = expandVMDisk(backingStorageInfo)
		}
		return nvramOut
	}
	return nil
}

func expandVMDisk(pr interface{}) *config.VmDisk {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		vmDiskOutput := &config.VmDisk{}

		if diskSizeBytes, ok := val["disk_size_bytes"]; ok && diskSizeBytes.(int) > 0 {
			vmDiskOutput.DiskSizeBytes = utils.Int64Ptr(int64(diskSizeBytes.(int)))
		}
		if storageContainer, ok := val["storage_container"]; ok && len(storageContainer.([]interface{})) > 0 {
			vmDiskOutput.StorageContainer = expandVMDiskContainerReference(storageContainer)
		}
		if storageConfig, ok := val["storage_config"]; ok && len(storageConfig.([]interface{})) > 0 {
			vmDiskOutput.StorageConfig = expandVMDiskStorageConfig(storageConfig)
		}
		if datasource, ok := val["data_source"]; ok && len(datasource.([]interface{})) > 0 {
			vmDiskOutput.DataSource = expandDataSource(datasource)
		}
		return vmDiskOutput
	}
	return nil
}

func expandVMDiskStorageConfig(pr interface{}) *config.VmDiskStorageConfig {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		storageConfig := &config.VmDiskStorageConfig{}

		if isFlashMode, ok := val["is_flash_mode_enabled"]; ok {
			storageConfig.IsFlashModeEnabled = utils.BoolPtr(isFlashMode.(bool))
		}
		return storageConfig
	}
	return nil
}

func expandDataSource(pr interface{}) *config.DataSource {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		dsOut := &config.DataSource{}

		if ref, ok := val["reference"]; ok {
			dsOut.Reference = expandOneOfDataSourceReference(ref)
		}
		return dsOut
	}
	return nil
}

func expandOneOfDataSourceReference(pr interface{}) *config.OneOfDataSourceReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		dataOut := &config.OneOfDataSourceReference{}

		if imgRef, ok := val["image_reference"]; ok && len(imgRef.([]interface{})) > 0 {
			imgI := imgRef.([]interface{})
			imgVal := imgI[0].(map[string]interface{})

			imgOut := config.NewImageReference()

			if imgExtID, ok := imgVal["image_ext_id"]; ok && len(imgExtID.(string)) > 0 {
				imgOut.ImageExtId = utils.StringPtr(imgExtID.(string))
			}
			dataOut.SetValue(*imgOut)
		}
		if vmdiskRef, ok := val["vm_disk_reference"]; ok && len(vmdiskRef.([]interface{})) > 0 {
			vmI := vmdiskRef.([]interface{})
			vmVal := vmI[0].(map[string]interface{})

			vmDiskOut := config.NewVmDiskReference()

			if diskExtID, ok := vmVal["disk_ext_id"]; ok && len(diskExtID.(string)) > 0 {
				vmDiskOut.DiskExtId = utils.StringPtr(diskExtID.(string))
			}
			if diskAdd, ok := vmVal["disk_address"]; ok && len(diskAdd.([]interface{})) > 0 {
				daI := diskAdd.([]interface{})
				diskVal := daI[0].(map[string]interface{})
				diskAddOut := config.DiskAddress{}
				if busType, ok := diskVal["bus_type"]; ok {
					const two, three, four, five, six = 2, 3, 4, 5, 6
					subMap := map[string]interface{}{
						"SCSI":  two,
						"IDE":   three,
						"PCI":   four,
						"SATA":  five,
						"SPAPR": six,
					}
					pVal := subMap[busType.(string)]
					p := config.DiskBusType(pVal.(int))
					diskAddOut.BusType = &p
				}
				if index, ok := diskVal["index"]; ok {
					diskAddOut.Index = utils.IntPtr(index.(int))
				}
				vmDiskOut.DiskAddress = &diskAddOut
			}
			if vmRef, ok := vmVal["vm_reference"]; ok && len(vmRef.([]interface{})) > 0 {
				vmDiskOut.VmReference = expandVMReference(vmRef)
			}
			dataOut.SetValue(*vmDiskOut)
		}
		return dataOut
	}
	return nil
}

func expandVMDiskContainerReference(pr interface{}) *config.VmDiskContainerReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		ownerRef := &config.VmDiskContainerReference{}

		if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
			ownerRef.ExtId = utils.StringPtr(extID.(string))
		}
		return ownerRef
	}
	return nil
}

func expandVMReference(pr interface{}) *config.VmReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		vmRef := &config.VmReference{}

		if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
			vmRef.ExtId = utils.StringPtr(extID.(string))
		}
		return vmRef
	}
	return nil
}

func expandVtpmConfig(pr interface{}) *config.VtpmConfig {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		vtpmConfig := &config.VtpmConfig{}

		if isEnabled, ok := val["is_vtpm_enabled"]; ok {
			vtpmConfig.IsVtpmEnabled = utils.BoolPtr(isEnabled.(bool))
		}
		return vtpmConfig
	}
	return nil
}

func expandApcConfig(pr interface{}) *config.ApcConfig {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		apcConfig := &config.ApcConfig{}

		if isEnabled, ok := val["is_apc_enabled"]; ok {
			apcConfig.IsApcEnabled = utils.BoolPtr(isEnabled.(bool))
		}
		if cpuModel, ok := val["cpu_model"]; ok {
			apcConfig.CpuModel = expandCPUModelReference(cpuModel)
		}
		return apcConfig
	}
	return nil
}

func expandCPUModelReference(pr interface{}) *config.CpuModelReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		cpuModel := &config.CpuModelReference{}

		if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
			cpuModel.ExtId = utils.StringPtr(extID.(string))
		}
		if name, ok := val["name"]; ok {
			cpuModel.Name = utils.StringPtr(name.(string))
		}

		return cpuModel
	}
	return nil
}

func expandADSFVmStorageConfig(pr interface{}) *config.ADSFVmStorageConfig {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		storageConfig := &config.ADSFVmStorageConfig{}

		if isFlash, ok := val["is_flash_mode_enabled"]; ok {
			storageConfig.IsFlashModeEnabled = utils.BoolPtr(isFlash.(bool))
		}
		if qosConfig, ok := val["qos_config"]; ok {
			storageConfig.QosConfig = expandQosConfig(qosConfig)
		}

		return storageConfig
	}
	return nil
}

func expandQosConfig(pr interface{}) *config.QosConfig {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		qos := &config.QosConfig{}

		if throttled, ok := val["throttled_iops"]; ok {
			qos.ThrottledIops = utils.IntPtr(throttled.(int))
		}
		return qos
	}
	return nil
}

// ExpandDiskOpts optionally provides resource config for explicit attribute checks (e.g. disk_address.index).
// When set, Index is left nil when not explicitly set so the API can assign the next available slot.
type ExpandDiskOpts struct {
	D               *schema.ResourceData
	DisksPath       string // e.g. "override_vm_config.0.disks" or "disks"
	DiskIndexOffset int    // offset for config path when expanding a subset of disks (e.g. new additions only)
}

func expandDisk(disk []interface{}, opts *ExpandDiskOpts) []config.Disk {
	if len(disk) > 0 {
		diskList := make([]config.Disk, len(disk))

		for k, v := range disk {
			val := v.(map[string]interface{})
			disk := config.Disk{}

			if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
				disk.ExtId = utils.StringPtr(extID.(string))
			}
			if diskAdd, ok := val["disk_address"]; ok {
				disk.DiskAddress = expandDiskAddress(diskAdd)
			}
			if backingInfo, ok := val["backing_info"]; ok {
				disk.BackingInfo = expandOneOfDiskBackingInfo(backingInfo)
			}

			diskList[k] = disk
		}

		// When index is not explicitly set in config, leave it nil so the API can assign (e.g. avoid SCSI 0 already in use).
		if opts != nil && opts.D != nil && opts.DisksPath != "" {
			offset := 0
			if opts.DiskIndexOffset > 0 {
				offset = opts.DiskIndexOffset
			}
			for k := range diskList {
				indexPath := opts.DisksPath + "." + strconv.Itoa(offset+k) + ".disk_address.0.index"
				if !common.IsExplicitlySet(opts.D, indexPath) {
					if diskList[k].DiskAddress != nil {
						diskList[k].DiskAddress.Index = nil
					}
				}
			}
		}
		return diskList
	}
	return nil
}

func expandDiskAddress(disk interface{}) *config.DiskAddress {
	if disk != nil && len(disk.([]interface{})) > 0 {
		daI := disk.([]interface{})
		diskVal := daI[0].(map[string]interface{})
		diskAddOut := config.DiskAddress{}
		if busType, ok := diskVal["bus_type"]; ok {
			diskAddOut.BusType = common.ExpandEnum[config.DiskBusType](busType.(string))
		}
		// Only set Index when explicitly set in config; omit from payload when not set so API can assign.
		if index, ok := diskVal["index"]; ok && index != nil {
			diskAddOut.Index = utils.IntPtr(index.(int))
		}
		return &diskAddOut
	}
	return nil
}

func expandOneOfDiskBackingInfo(pr interface{}) *config.OneOfDiskBackingInfo {
	if pr != nil && len(pr.([]interface{})) > 0 {
		backInfoOut := &config.OneOfDiskBackingInfo{}
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})

		if vmDisk, ok := val["vm_disk"]; ok && len(vmDisk.([]interface{})) > 0 {
			vmDiskOut := config.NewVmDisk()
			vmI := vmDisk.([]interface{})
			vmVal := vmI[0].(map[string]interface{})

			if diskBytes, ok := vmVal["disk_size_bytes"]; ok && diskBytes.(int) > 0 {
				vmDiskOut.DiskSizeBytes = utils.Int64Ptr(int64(diskBytes.(int)))
			}
			if storageContainer, ok := vmVal["storage_container"]; ok && len(storageContainer.([]interface{})) > 0 {
				vmDiskOut.StorageContainer = expandVMDiskContainerReference(storageContainer)
			}
			if storageCfg, ok := vmVal["storage_config"]; ok && len(storageCfg.([]interface{})) > 0 {
				vmDiskOut.StorageConfig = expandVMDiskStorageConfig(storageCfg)
			}
			if ds, ok := vmVal["data_source"]; ok && len(ds.([]interface{})) > 0 {
				vmDiskOut.DataSource = expandDataSource(ds)
			}

			backInfoOut.SetValue(*vmDiskOut)
		}
		if adfs, ok := val["adfs_volume_group_reference"]; ok && len(adfs.([]interface{})) > 0 {
			adfsOut := config.NewADSFVolumeGroupReference()
			adI := adfs.([]interface{})
			adVal := adI[0].(map[string]interface{})

			if vgExtID, ok := adVal["volume_group_ext_id"]; ok {
				adfsOut.VolumeGroupExtId = utils.StringPtr(vgExtID.(string))
			}

			backInfoOut.SetValue(*adfsOut)
		}
		return backInfoOut
	}
	return nil
}

func expandCdRom(cd []interface{}) []config.CdRom {
	if len(cd) > 0 {
		cdList := make([]config.CdRom, len(cd))

		for k, v := range cd {
			val := v.(map[string]interface{})
			cds := config.CdRom{}

			if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
				cds.ExtId = utils.StringPtr(extID.(string))
			}
			if diskAdd, ok := val["disk_address"]; ok && len(diskAdd.([]interface{})) > 0 {
				cds.DiskAddress = expandCdRomAddress(diskAdd)
			}
			if backingInfo, ok := val["backing_info"]; ok && len(backingInfo.([]interface{})) > 0 {
				cds.BackingInfo = expandVMDisk(backingInfo)
			}
			if isoType, ok := val["iso_type"]; ok && len(isoType.(string)) > 0 {
				const two, three, four = 2, 3, 4
				subMap := map[string]interface{}{
					"OTHER":               two,
					"GUEST_TOOLS":         three,
					"GUEST_CUSTOMIZATION": four,
				}
				pVal := subMap[isoType.(string)]
				p := config.IsoType(pVal.(int))
				cds.IsoType = &p
			}

			cdList[k] = cds
		}
		return cdList
	}
	return nil
}

func expandCdRomAddress(disk interface{}) *config.CdRomAddress {
	if disk != nil && len(disk.([]interface{})) > 0 {
		cdRomAdd := &config.CdRomAddress{}
		adI := disk.([]interface{})
		adVal := adI[0].(map[string]interface{})

		if busType, ok := adVal["bus_type"]; ok {
			const two, three = 2, 3
			subMap := map[string]interface{}{
				"IDE":  two,
				"SATA": three,
			}
			pVal := subMap[busType.(string)]
			p := config.CdRomBusType(pVal.(int))
			cdRomAdd.BusType = &p
		}
		if index, ok := adVal["index"]; ok {
			cdRomAdd.Index = utils.IntPtr(index.(int))
		}
		return cdRomAdd
	}
	return nil
}

func expandGpu(gpu []interface{}) []config.Gpu {
	if len(gpu) > 0 {
		gpuList := make([]config.Gpu, len(gpu))

		for k, v := range gpu {
			gpus := config.Gpu{}
			val := v.(map[string]interface{})

			if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
				gpus.ExtId = utils.StringPtr(extID.(string))
			}
			if mode, ok := val["mode"]; ok {
				const two, three, four = 2, 3, 4
				subMap := map[string]interface{}{
					"PASSTHROUGH_GRAPHICS": two,
					"PASSTHROUGH_COMPUTE":  three,
					"VIRTUAL":              four,
				}
				pVal := subMap[mode.(string)]
				p := config.GpuMode(pVal.(int))
				gpus.Mode = &p
			}
			if deviceID, ok := val["device_id"]; ok {
				gpus.DeviceId = utils.IntPtr(deviceID.(int))
			}
			if vendor, ok := val["vendor"]; ok {
				const two, three, four = 2, 3, 4
				subMap := map[string]interface{}{
					"NVIDIA": two,
					"INTEL":  three,
					"AMD":    four,
				}
				pVal := subMap[vendor.(string)]
				p := config.GpuVendor(pVal.(int))
				gpus.Vendor = &p
			}
			if pciAddress, ok := val["pci_address"]; ok && len(pciAddress.([]interface{})) > 0 {
				pciObj := config.SBDF{}
				pciI := pciAddress.([]interface{})
				pciVal := pciI[0].(map[string]interface{})

				if pciVal["segment"] != nil {
					pciObj.Segment = utils.IntPtr(pciVal["segment"].(int))
				}
				if pciVal["bus"] != nil {
					pciObj.Bus = utils.IntPtr(pciVal["bus"].(int))
				}
				if pciVal["device"] != nil {
					pciObj.Device = utils.IntPtr(pciVal["device"].(int))
				}
				if pciVal["func"] != nil {
					pciObj.Func = utils.IntPtr(pciVal["func"].(int))
				}
				gpus.PciAddress = &pciObj
			}
			gpuList[k] = gpus
		}
		return gpuList
	}
	return nil
}

func expandSerialPort(serial []interface{}) []config.SerialPort {
	if len(serial) > 0 {
		serialPortList := make([]config.SerialPort, len(serial))

		for k, v := range serial {
			val := v.(map[string]interface{})
			serials := config.SerialPort{}

			if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
				serials.ExtId = utils.StringPtr(extID.(string))
			}
			if isConn, ok := val["is_connected"]; ok {
				serials.IsConnected = utils.BoolPtr(isConn.(bool))
			}
			if index, ok := val["index"]; ok {
				serials.Index = utils.IntPtr(index.(int))
			}

			serialPortList[k] = serials
		}

		return serialPortList
	}
	return nil
}

func expandProtectionPolicyState(pr interface{}) *config.ProtectionPolicyState {
	if pr != nil && len(pr.([]interface{})) > 0 {
		policyState := &config.ProtectionPolicyState{}

		prI := pr.([]interface{})
		prVal := prI[0].(map[string]interface{})

		if policy, ok := prVal["policy"]; ok {
			policyState.Policy = expandPolicyReference(policy)
		}
		return policyState
	}
	return nil
}

func expandPolicyReference(pr interface{}) *config.PolicyReference {
	if pr != nil && len(pr.([]interface{})) > 0 {
		prI := pr.([]interface{})
		val := prI[0].(map[string]interface{})
		ownerRef := &config.PolicyReference{}

		if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
			ownerRef.ExtId = utils.StringPtr(extID.(string))
		}
		return ownerRef
	}
	return nil
}

// extractTaskReferenceFromResponse extracts TaskReference from API response using reflection
func extractTaskReferenceFromResponse(resp interface{}) (import1.TaskReference, error) {
	respValue := reflect.ValueOf(resp)
	if respValue.Kind() == reflect.Pointer {
		respValue = respValue.Elem()
	}
	dataField := respValue.FieldByName("Data")
	if !dataField.IsValid() {
		return import1.TaskReference{}, fmt.Errorf("unexpected response structure: Data field not found")
	}
	getValueMethod := dataField.MethodByName("GetValue")
	if !getValueMethod.IsValid() {
		return import1.TaskReference{}, fmt.Errorf("unexpected response structure: GetValue method not found")
	}
	result := getValueMethod.Call(nil)[0].Interface()
	taskRef, ok := result.(import1.TaskReference)
	if !ok {
		return import1.TaskReference{}, fmt.Errorf("unexpected response type: expected TaskReference")
	}
	return taskRef, nil
}

// powerOnVM performs a single power-on API call. Retries are handled at the task layer in callForPowerOnVM.
func powerOnVM(ctx context.Context, conn *vmm.Client, vmID *string) (import1.TaskReference, error) {
	getVmByIdRequest := import3.GetVmByIdRequest{
		ExtId: vmID,
	}
	readResp, errR := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
	if errR != nil {
		return import1.TaskReference{}, fmt.Errorf("error while fetching vm : %v", errR)
	}

	args := make(map[string]interface{})

	args["If-Match"] = getEtagHeader(readResp, conn)

	powerOnVmRequest := import3.PowerOnVmRequest{
		ExtId: vmID,
	}
	resp, err := conn.VMAPIInstance.PowerOnVm(ctx, &powerOnVmRequest, args)
	if err != nil {
		return import1.TaskReference{}, fmt.Errorf("error powering on VM: %v", err)
	}

	taskRef, err := extractTaskReferenceFromResponse(resp)
	if err != nil {
		return import1.TaskReference{}, fmt.Errorf("error extracting task reference from power on response: %v", err)
	}
	log.Printf("[DEBUG] PowerOn Response: TaskReference ExtId: %s", utils.StringValue(taskRef.ExtId))
	return taskRef, nil
}

// powerOffVM performs a single power-off API call. Retries are handled at the task layer in callForPowerOffVM.
func powerOffVM(ctx context.Context, conn *vmm.Client, vmID *string) (import1.TaskReference, error) {
	getVmByIdRequest := import3.GetVmByIdRequest{
		ExtId: vmID,
	}
	readResp, errR := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
	if errR != nil {
		return import1.TaskReference{}, fmt.Errorf("error while fetching vm : %v", errR)
	}

	args := make(map[string]interface{})

	args["If-Match"] = getEtagHeader(readResp, conn)

	powerOffVmRequest := import3.PowerOffVmRequest{
		ExtId: vmID,
	}
	resp, err := conn.VMAPIInstance.PowerOffVm(ctx, &powerOffVmRequest, args)
	if err != nil {
		return import1.TaskReference{}, fmt.Errorf("error powering off VM: %v", err)
	}

	taskRef, err := extractTaskReferenceFromResponse(resp)
	if err != nil {
		return import1.TaskReference{}, fmt.Errorf("error extracting task reference from power off response: %v", err)
	}
	log.Printf("[DEBUG] PowerOff Response: TaskReference ExtId: %s", utils.StringValue(taskRef.ExtId))
	return taskRef, nil
}

func flattenPowerState(pr *config.PowerState) string {
	if pr != nil {
		const two, three, four, five = 2, 3, 4, 5
		if *pr == config.PowerState(two) {
			return "ON"
		}
		if *pr == config.PowerState(three) {
			return "OFF"
		}
		if *pr == config.PowerState(four) {
			return "PAUSED"
		}
		if *pr == config.PowerState(five) {
			return "UNDETERMINED"
		}
	}
	return "UNKNOWN"
}

const (
	// maxPowerRetries is used for both API-layer retries (power-on/power-off call) and task-layer retries (wait for task).
	maxPowerRetries     = 10
	powerTaskRetryDelay = 5 * time.Second
)

func callForPowerOffVM(ctx context.Context, conn *vmm.Client, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	prismConn := meta.(*conns.Client).PrismAPI
	var lastErr error
	var taskUUID *string

	for taskAttempt := 0; taskAttempt < maxPowerRetries; taskAttempt++ {
		getVmByIdRequest := import3.GetVmByIdRequest{
			ExtId: utils.StringPtr(d.Id()),
		}
		readResp, errR := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if errR != nil {
			return diag.Errorf("error while reading vm : %v", errR)
		}
		vmResp := readResp.Data.GetValue().(config.Vm)
		currentPower := vmResp.PowerState.GetName()
		log.Printf("[DEBUG] Power-off task attempt %d/%d: VM current power_state=%s", taskAttempt+1, maxPowerRetries, currentPower)
		if currentPower == "OFF" {
			log.Printf("[DEBUG] VM is already in OFF state")
			return nil
		}

		TaskRef, err := powerOffVM(ctx, conn, utils.StringPtr(d.Id()))
		if err != nil {
			lastErr = err
			if taskAttempt < maxPowerRetries-1 {
				log.Printf("[DEBUG] Power-off API failed (attempt %d/%d), retrying in %v: %v",
					taskAttempt+1, maxPowerRetries, powerTaskRetryDelay, err)
				select {
				case <-ctx.Done():
					return diag.FromErr(ctx.Err())
				case <-time.After(powerTaskRetryDelay):
					continue
				}
			}
			return diag.Errorf("error while powering off Virtual Machine after %d attempts: %v", maxPowerRetries, err)
		}
		taskUUID = TaskRef.ExtId

		stateConf := &resource.StateChangeConf{
			Pending: []string{"PENDING", "RUNNING", "QUEUED"},
			Target:  []string{"SUCCEEDED"},
			Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, prismConn, utils.StringValue(taskUUID)),
			Timeout: d.Timeout(schema.TimeoutCreate),
		}

		_, errWaitTask := stateConf.WaitForStateContext(ctx)
		if errWaitTask == nil {
			log.Printf("[DEBUG] Power-off task reported SUCCEEDED for task %s; verifying VM power_state", utils.StringValue(taskUUID))
			getVmByIdRequest := import3.GetVmByIdRequest{
				ExtId: utils.StringPtr(d.Id()),
			}
			verifyResp, errV := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
			if errV != nil {
				log.Printf("[DEBUG] Could not re-read VM after task success: %v", errV)
				return nil
			}
			verifyVM := verifyResp.Data.GetValue().(config.Vm)
			actualPower := verifyVM.PowerState.GetName()
			log.Printf("[DEBUG] VM power_state after task: %s (expected OFF)", actualPower)
			if actualPower != "OFF" {
				log.Printf("[DEBUG] WARNING: Task reported SUCCEEDED but VM power_state is %s (expected OFF) - possible backend inconsistency or race", actualPower)
			}
			return nil
		}
		lastErr = errWaitTask
		if taskAttempt < maxPowerRetries-1 {
			log.Printf("[DEBUG] Power-off task failed or timed out (attempt %d/%d), retrying API call and task in %v: %v",
				taskAttempt+1, maxPowerRetries, powerTaskRetryDelay, errWaitTask)
			select {
			case <-ctx.Done():
				return diag.FromErr(ctx.Err())
			case <-time.After(powerTaskRetryDelay):
				// continue to next task retry
			}
		}
	}
	log.Printf("[DEBUG] Power-off failed after %d attempts; last error: %v", maxPowerRetries, lastErr)
	return diag.Errorf("error waiting for virtual machine (%s) to power off after %d attempts: %s",
		utils.StringValue(taskUUID), maxPowerRetries, lastErr)
}

func callForPowerOnVM(ctx context.Context, conn *vmm.Client, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	prismConn := meta.(*conns.Client).PrismAPI
	var lastErr error
	var taskUUID *string

	for taskAttempt := 0; taskAttempt < maxPowerRetries; taskAttempt++ {
		getVmByIdRequest := import3.GetVmByIdRequest{
			ExtId: utils.StringPtr(d.Id()),
		}
		readResp, errR := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if errR != nil {
			return diag.Errorf("error while reading vm : %v", errR)
		}
		vmResp := readResp.Data.GetValue().(config.Vm)
		currentPower := vmResp.PowerState.GetName()
		log.Printf("[DEBUG] Power-on task attempt %d/%d: VM current power_state=%s", taskAttempt+1, maxPowerRetries, currentPower)
		if currentPower == "ON" {
			log.Printf("[DEBUG] VM is already in ON state")
			return nil
		}

		TaskRef, err := powerOnVM(ctx, conn, utils.StringPtr(d.Id()))
		if err != nil {
			lastErr = err
			if taskAttempt < maxPowerRetries-1 {
				log.Printf("[DEBUG] Power-on API failed (attempt %d/%d), retrying in %v: %v",
					taskAttempt+1, maxPowerRetries, powerTaskRetryDelay, err)
				select {
				case <-ctx.Done():
					return diag.FromErr(ctx.Err())
				case <-time.After(powerTaskRetryDelay):
					continue
				}
			}
			return diag.Errorf("error while powering on Virtual Machine after %d attempts: %v", maxPowerRetries, err)
		}
		taskUUID = TaskRef.ExtId
		log.Printf("[DEBUG] PowerOn Response: TaskReference ExtId: %s (waiting for task)", utils.StringValue(taskUUID))

		stateConf := &resource.StateChangeConf{
			Pending: []string{"PENDING", "RUNNING", "QUEUED"},
			Target:  []string{"SUCCEEDED"},
			Refresh: common.TaskStateRefreshPrismTaskGroupFunc(ctx, prismConn, utils.StringValue(taskUUID)),
			Timeout: d.Timeout(schema.TimeoutUpdate),
		}

		_, errWaitTask := stateConf.WaitForStateContext(ctx)
		if errWaitTask == nil {
			log.Printf("[DEBUG] Power-on task reported SUCCEEDED for task %s; verifying VM power_state", utils.StringValue(taskUUID))
			getVmByIdRequest := import3.GetVmByIdRequest{
				ExtId: utils.StringPtr(d.Id()),
			}
			verifyResp, errV := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
			if errV != nil {
				log.Printf("[DEBUG] Could not re-read VM after task success: %v", errV)
				return nil
			}
			verifyVM := verifyResp.Data.GetValue().(config.Vm)
			actualPower := verifyVM.PowerState.GetName()
			log.Printf("[DEBUG] VM power_state after task: %s (expected ON)", actualPower)
			if actualPower != "ON" {
				log.Printf("[DEBUG] WARNING: Task reported SUCCEEDED but VM power_state is %s (expected ON) - possible backend inconsistency or race", actualPower)
			}
			return nil
		}
		lastErr = errWaitTask
		if taskAttempt < maxPowerRetries-1 {
			log.Printf("[DEBUG] Power-on task failed or timed out (attempt %d/%d), retrying API call and task in %v: %v",
				taskAttempt+1, maxPowerRetries, powerTaskRetryDelay, errWaitTask)
			select {
			case <-ctx.Done():
				return diag.FromErr(ctx.Err())
			case <-time.After(powerTaskRetryDelay):
				// continue to next task retry
			}
		}
	}
	log.Printf("[DEBUG] Power-on failed after %d attempts; last error: %v", maxPowerRetries, lastErr)
	return diag.Errorf("error waiting for virtual machine (%s) to power on after %d attempts: %s",
		utils.StringValue(taskUUID), maxPowerRetries, lastErr)
}

func diffConfig(oldValue []interface{}, newValue []interface{}) ([]interface{}, []interface{}, []interface{}) {
	newlyAdded := make([]interface{}, 0)
	removed := make([]interface{}, 0)
	updated := make([]interface{}, 0)

	// check for newly added
	for _, newItem := range newValue {
		found := false
		for _, oldItem := range oldValue {
			if reflect.DeepEqual(newItem, oldItem) {
				found = true
				break
			}
		}
		if !found {
			newlyAdded = append(newlyAdded, newItem)
		}
	}

	// check for removed
	for _, oldItem := range oldValue {
		found := false
		for _, newItem := range newValue {
			if reflect.DeepEqual(oldItem, newItem) {
				found = true
				break
			}
		}
		if !found {
			removed = append(removed, oldItem)
		}
	}

	for _, oldItem := range oldValue {
		oldMap := oldItem.(map[string]interface{})

		if oldMap["ext_id"] != "" {
			for _, newItem := range newValue {
				if oldMap["ext_id"] == newItem.(map[string]interface{})["ext_id"] {
					// Only add to updated if the items are actually different
					if !reflect.DeepEqual(oldItem, newItem) {
						updated = append(updated, newItem)
					}
					break
				}
			}
		}
	}

	// deleting updated list from newly added and removed
	for _, item := range updated {
		itemMap := item.(map[string]interface{})

		for i, newItem := range newlyAdded {
			newMap := newItem.(map[string]interface{})

			if newMap["ext_id"] == itemMap["ext_id"] {
				newlyAdded = append(newlyAdded[:i], newlyAdded[i+1:]...)
			}
		}

		for i, oldItem := range removed {
			oldMap := oldItem.(map[string]interface{})

			if oldMap["ext_id"] == itemMap["ext_id"] {
				removed = append(removed[:i], removed[i+1:]...)
			}
		}
	}

	return newlyAdded, removed, updated
}

// Check if VM is in power off state to perform update operations
func checkForHotPlugChanges(d *schema.ResourceData) bool {
	if d.HasChange("num_cores_per_socket") ||
		d.HasChange("num_threads_per_core") || d.HasChange("cd_roms") || d.HasChange("num_numa_nodes") ||
		d.HasChange("cluster") || d.HasChange("is_cpu_passthrough_enabled") || d.HasChange("enabled_cpu_features") ||
		d.HasChange("is_vcpu_hard_pinning_enabled") || d.HasChange("guest_customization") || d.HasChange("guest_tools") ||
		d.HasChange("serial_ports") || d.HasChange("gpus") || d.HasChange("boot_config") || d.HasChange("is_cpu_hotplug_enabled") {
		return true
	}
	return false
}

func checkMemoryAndSocketsChange(d *schema.ResourceData) bool {
	if d.HasChange("memory_size_bytes") || d.HasChange("num_sockets") {
		return true
	}
	return false
}

func checkMemoryAndSocketsDecreased(d *schema.ResourceData) bool {
	if checkMemoryAndSocketsChange(d) {
		oldMemory, newMemory := d.GetChange("memory_size_bytes")
		oldSockets, newSockets := d.GetChange("num_sockets")
		if newMemory.(int) < oldMemory.(int) || newSockets.(int) < oldSockets.(int) {
			return true
		}
	}
	return false
}

func isVMPowerOff(ctx context.Context, d *schema.ResourceData, conn *vmm.Client) bool {
	getVmByIdRequest := import3.GetVmByIdRequest{
		ExtId: utils.StringPtr(d.Id()),
	}
	readResp, err := conn.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
	if err != nil {
		return false
	}
	vmResp := readResp.Data.GetValue().(config.Vm)

	return vmResp.PowerState.GetName() == "OFF"
}

// resourceNutanixVirtualMachineV2StateUpgradeV0 migrates legacy NIC backing fields into the new schema.
// Specifically:
// - nics[*].backing_info -> nics[*].nic_backing_info[0].virtual_ethernet_nic
func resourceNutanixVirtualMachineV2StateUpgradeV0(ctx context.Context, rawState map[string]interface{}, meta interface{}) (map[string]interface{}, error) {
	nicsRaw, ok := rawState["nics"]
	if !ok || nicsRaw == nil {
		return rawState, nil
	}

	nics, ok := nicsRaw.([]interface{})
	if !ok || len(nics) == 0 {
		return rawState, nil
	}

	for _, nicItem := range nics {
		nicMap, ok := nicItem.(map[string]interface{})
		if !ok {
			continue
		}

		// If new field already present, do nothing.
		if v, ok := nicMap["nic_backing_info"]; ok {
			if list, ok := v.([]interface{}); ok && len(list) > 0 {
				continue
			}
		}

		// Migrate legacy backing_info into nic_backing_info.virtual_ethernet_nic.
		backingRaw, ok := nicMap["backing_info"]
		if !ok || backingRaw == nil {
			// don't return; we may still migrate network_info below
		} else {
			backingList, ok := backingRaw.([]interface{})
			if ok && len(backingList) > 0 {
				nicMap["nic_backing_info"] = []interface{}{
					map[string]interface{}{
						"virtual_ethernet_nic": backingList,
					},
				}
			}
		}

		// If new field already present, do nothing.
		if v, ok := nicMap["nic_network_info"]; ok {
			if list, ok := v.([]interface{}); ok && len(list) > 0 {
				continue
			}
		}

		// Migrate legacy network_info into nic_network_info.virtual_ethernet_nic_network_info.
		networkRaw, ok := nicMap["network_info"]
		if !ok || networkRaw == nil {
			continue
		}
		networkList, ok := networkRaw.([]interface{})
		if !ok || len(networkList) == 0 {
			continue
		}

		nicMap["nic_network_info"] = []interface{}{
			map[string]interface{}{
				"virtual_ethernet_nic_network_info": networkList,
			},
		}
	}

	return rawState, nil
}

// isAPIPA reports whether s is an IPv4 link-local / APIPA address (169.254.0.0/16).
// A guest can assign itself one before DHCP completes, and AHV then reports it, so a
// caller waiting for a usable address must skip them and keep polling (issue #871).
func isAPIPA(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil && ip.IsLinkLocalUnicast()
}

// getFirstIPAddress returns the first available IP address from a NIC.
// It checks both DHCP learned IPs and statically configured IPs.
func getFirstIPAddress(nic config.Nic, routable bool) string {
	if nic.NetworkInfo == nil {
		return ""
	}
	// Check for DHCP learned IPs first
	if nic.NetworkInfo.Ipv4Info != nil {
		for _, ip := range nic.NetworkInfo.Ipv4Info.LearnedIpAddresses {
			if ip.Value != nil && (!routable || !isAPIPA(*ip.Value)) {
				return *ip.Value
			}
		}
	}
	// Check for statically configured IP
	if nic.NetworkInfo.Ipv4Config != nil && nic.NetworkInfo.Ipv4Config.IpAddress != nil && nic.NetworkInfo.Ipv4Config.IpAddress.Value != nil {
		return *nic.NetworkInfo.Ipv4Config.IpAddress.Value
	}
	return ""
}

// firstIPAddress returns the address of the first NIC that has one (see
// getFirstIPAddress). The IP wait ends once it returns an address.
func firstIPAddress(nics []config.Nic, routable bool) string {
	for _, nic := range nics {
		if ip := getFirstIPAddress(nic, routable); ip != "" {
			return ip
		}
	}
	return ""
}

// waitForIPDuration returns how long create waits for an IP: timeoutMinutes, capped so
// that at least waitForIPReadMargin of ctx's deadline remains for the read that follows.
// It returns 0 (no wait) when timeoutMinutes < 1 or no time is left.
func waitForIPDuration(ctx context.Context, timeoutMinutes int, now time.Time) time.Duration {
	if timeoutMinutes < 1 {
		return 0
	}
	wait := time.Duration(timeoutMinutes) * time.Minute
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := deadline.Sub(now) - waitForIPReadMargin; remaining < wait {
			if remaining <= 0 {
				log.Printf("[WARN] no time left for create to wait for an IP; skipping the wait")
				return 0
			}
			log.Printf("[WARN] wait_for_ip_timeout (%d minutes) exceeds the time left for create; waiting %s", timeoutMinutes, remaining)
			wait = remaining
		}
	}
	return wait
}

func waitForIPRefreshFunc(ctx context.Context, client *vmm.Client, vmUUID string, routable bool) resource.StateRefreshFunc {
	return func() (interface{}, string, error) {
		getVmByIdRequest := import3.GetVmByIdRequest{
			ExtId: utils.StringPtr(vmUUID),
		}
		resp, err := client.VMAPIInstance.GetVmById(ctx, &getVmByIdRequest)
		if err != nil {
			return nil, "", err
		}

		getResp := resp.Data.GetValue().(config.Vm)

		if firstIPAddress(getResp.Nics, routable) != "" {
			return resp, "AVAILABLE", nil
		}
		log.Printf("[DEBUG] VM %s: no usable IP reported yet (routable = %t); waiting", vmUUID, routable)
		return resp, "WAITING", nil
	}
}

func expandProjectReference(pr []interface{}) *config.ProjectReference {
	if len(pr) > 0 {
		val := pr[0].(map[string]interface{})
		project := config.ProjectReference{}
		if extID, ok := val["ext_id"]; ok && len(extID.(string)) > 0 {
			log.Printf("[DEBUG] Project ExtID: %s", extID.(string))
			project.ExtId = utils.StringPtr(extID.(string))
		}
		return &project
	}
	return nil
}

func prepareVMConfigFromMap(m map[string]interface{}) *config.Vm {
	body := &config.Vm{}
	if extID, ok := m["ext_id"]; ok {
		body.ExtId = utils.StringPtr(extID.(string))
	}
	if name, ok := m["name"]; ok {
		body.Name = utils.StringPtr(name.(string))
	}
	if desc, ok := m["description"]; ok {
		body.Description = utils.StringPtr(desc.(string))
	}
	if source, ok := m["source"]; ok {
		body.Source = expandVMSourceReference(source)
	}
	if numSock, ok := m["num_sockets"]; ok {
		body.NumSockets = utils.IntPtr(numSock.(int))
	}
	if numCoresPerSock, ok := m["num_cores_per_socket"]; ok {
		body.NumCoresPerSocket = utils.IntPtr(numCoresPerSock.(int))
	}
	if numThreadsPerCore, ok := m["num_threads_per_core"]; ok {
		body.NumThreadsPerCore = utils.IntPtr(numThreadsPerCore.(int))
	}
	if numNumaNodes, ok := m["num_numa_nodes"]; ok {
		body.NumNumaNodes = utils.IntPtr(numNumaNodes.(int))
	}
	if memorySize, ok := m["memory_size_bytes"]; ok {
		body.MemorySizeBytes = utils.Int64Ptr(int64(memorySize.(int)))
	}
	if isVcpuEnabled, ok := m["is_vcpu_hard_pinning_enabled"]; ok {
		body.IsVcpuHardPinningEnabled = utils.BoolPtr(isVcpuEnabled.(bool))
	}
	if isCPUPassThrough, ok := m["is_cpu_passthrough_enabled"]; ok {
		body.IsCpuPassthroughEnabled = utils.BoolPtr(isCPUPassThrough.(bool))
	}
	if cpuFeatures, ok := m["enabled_cpu_features"]; ok {
		body.EnabledCpuFeatures = expandCPUFeature(cpuFeatures.([]interface{}))
	}
	if memoryOverCommit, ok := m["is_memory_overcommit_enabled"]; ok {
		body.IsMemoryOvercommitEnabled = utils.BoolPtr(memoryOverCommit.(bool))
	}
	if isGpuConsole, ok := m["is_gpu_console_enabled"]; ok {
		body.IsGpuConsoleEnabled = utils.BoolPtr(isGpuConsole.(bool))
	}
	if isCPUHotplugEnabled, ok := m["is_cpu_hotplug_enabled"]; ok {
		body.IsCpuHotplugEnabled = utils.BoolPtr(isCPUHotplugEnabled.(bool))
	}
	if isScsiControllerEnabled, ok := m["is_scsi_controller_enabled"]; ok {
		body.IsScsiControllerEnabled = utils.BoolPtr(isScsiControllerEnabled.(bool))
	}
	if genUUID, ok := m["generation_uuid"]; ok {
		body.GenerationUuid = utils.StringPtr(genUUID.(string))
	}
	if bios, ok := m["bios_uuid"]; ok {
		body.BiosUuid = utils.StringPtr(bios.(string))
	}
	if categories, ok := m["categories"]; ok {
		body.Categories = expandCategoryReference(common.InterfaceToSlice(categories))
	}
	if project, ok := m["project"]; ok {
		body.Project = expandProjectReference(project.([]interface{}))
	}
	if ownerRef, ok := m["ownership_info"]; ok {
		body.OwnershipInfo = expandOwnershipInfo(ownerRef)
	}
	if host, ok := m["host"]; ok {
		body.Host = expandHostReference(host)
	}
	if cls, ok := m["cluster"]; ok {
		body.Cluster = expandClusterReference(cls)
	}
	if availabilityZone, ok := m["availability_zone"]; ok {
		body.AvailabilityZone = expandAvailabilityZoneReference(availabilityZone)
	}
	if guestCstm, ok := m["guest_customization"]; ok {
		body.GuestCustomization = expandTemplateGuestCustomizationParams(guestCstm)
	}
	if guestTools, ok := m["guest_tools"]; ok {
		body.GuestTools = expandGuestTools(guestTools)
	}
	if hardwareClock, ok := m["hardware_clock_timezone"]; ok {
		body.HardwareClockTimezone = utils.StringPtr(hardwareClock.(string))
	}
	if isBranding, ok := m["is_branding_enabled"]; ok {
		body.IsBrandingEnabled = utils.BoolPtr(isBranding.(bool))
	}
	if bootConfig, ok := m["boot_config"]; ok {
		body.BootConfig = expandOneOfVMBootConfig(bootConfig)
	}
	if vgaConsole, ok := m["is_vga_console_enabled"]; ok {
		body.IsVgaConsoleEnabled = utils.BoolPtr(vgaConsole.(bool))
	}
	if machineType, ok := m["machine_type"]; ok {
		body.MachineType = common.ExpandEnum[config.MachineType](machineType)
	}
	if vtpmConfig, ok := m["vtpm_config"]; ok {
		body.VtpmConfig = expandVtpmConfig(vtpmConfig)
	}
	if isAgentVM, ok := m["is_agent_vm"]; ok {
		body.IsAgentVm = utils.BoolPtr(isAgentVM.(bool))
	}
	if apcConfig, ok := m["apc_config"]; ok {
		body.ApcConfig = expandApcConfig(apcConfig)
	}
	if storageConfig, ok := m["storage_config"]; ok {
		body.StorageConfig = expandADSFVmStorageConfig(storageConfig)
	}
	if disks, ok := m["disks"]; ok {
		body.Disks = expandDisk(disks.([]interface{}), nil)
	}
	if cdroms, ok := m["cd_roms"]; ok {
		body.CdRoms = expandCdRom(cdroms.([]interface{}))
	}
	if nics, ok := m["nics"]; ok {
		body.Nics = expandNic(nics.([]interface{}), nil, "")
	}
	if gpus, ok := m["gpus"]; ok {
		body.Gpus = expandGpu(gpus.([]interface{}))
	}
	if serialPorts, ok := m["serial_ports"]; ok {
		body.SerialPorts = expandSerialPort(serialPorts.([]interface{}))
	}
	if protectionType, ok := m["protection_type"]; ok {
		body.ProtectionType = common.ExpandEnum[config.ProtectionType](protectionType)
	}
	if protectionPolicyState, ok := m["protection_policy_state"]; ok {
		body.ProtectionPolicyState = expandProtectionPolicyState(protectionPolicyState)
	}
	return body
}

func resourceDataToMap(d *schema.ResourceData, schemaMap map[string]*schema.Schema) map[string]interface{} {
	result := make(map[string]interface{})
	for key := range schemaMap {
		if v, ok := d.GetOk(key); ok {
			result[key] = v
		}
	}
	return result
}

func extractVMConfigFields(getResp config.Vm) (map[string]interface{}, diag.Diagnostics) {
	fields := make(map[string]interface{})
	var diags diag.Diagnostics

	fields["name"] = getResp.Name
	fields["ext_id"] = getResp.ExtId
	fields["description"] = getResp.Description

	if getResp.CreateTime != nil {
		fields["create_time"] = getResp.CreateTime.String()
	}
	if getResp.UpdateTime != nil {
		fields["update_time"] = getResp.UpdateTime.String()
	}
	fields["source"] = flattenVMSourceReference(getResp.Source)
	fields["num_sockets"] = getResp.NumSockets
	fields["num_cores_per_socket"] = getResp.NumCoresPerSocket
	fields["num_threads_per_core"] = getResp.NumThreadsPerCore
	fields["num_numa_nodes"] = getResp.NumNumaNodes
	fields["memory_size_bytes"] = getResp.MemorySizeBytes
	fields["is_vcpu_hard_pinning_enabled"] = getResp.IsVcpuHardPinningEnabled
	fields["is_cpu_passthrough_enabled"] = getResp.IsCpuPassthroughEnabled
	fields["enabled_cpu_features"] = flattenCPUFeature(getResp.EnabledCpuFeatures)
	fields["is_memory_overcommit_enabled"] = getResp.IsMemoryOvercommitEnabled
	fields["is_gpu_console_enabled"] = getResp.IsGpuConsoleEnabled
	fields["is_cpu_hotplug_enabled"] = getResp.IsCpuHotplugEnabled
	fields["is_scsi_controller_enabled"] = getResp.IsScsiControllerEnabled
	fields["generation_uuid"] = getResp.GenerationUuid
	fields["bios_uuid"] = getResp.BiosUuid
	fields["categories"] = flattenCategoryReference(getResp.Categories)
	fields["project"] = flattenProjectReference(getResp.Project)
	fields["ownership_info"] = flattenOwnershipInfo(getResp.OwnershipInfo)
	fields["host"] = flattenHostReference(getResp.Host)
	fields["cluster"] = flattenClusterReference(getResp.Cluster)
	fields["availability_zone"] = flattenAvailabilityZoneReference(getResp.AvailabilityZone)
	fields["guest_customization"] = flattenGuestCustomizationParams(getResp.GuestCustomization)
	fields["guest_tools"] = flattenGuestTools(getResp.GuestTools)
	fields["hardware_clock_timezone"] = getResp.HardwareClockTimezone
	fields["is_branding_enabled"] = getResp.IsBrandingEnabled
	fields["boot_config"] = flattenOneOfVMBootConfig(getResp.BootConfig)
	fields["is_vga_console_enabled"] = getResp.IsVgaConsoleEnabled
	fields["machine_type"] = flattenMachineType(getResp.MachineType)
	fields["power_state"] = flattenPowerState(getResp.PowerState)
	fields["vtpm_config"] = flattenVtpmConfig(getResp.VtpmConfig)
	fields["is_agent_vm"] = getResp.IsAgentVm
	fields["apc_config"] = flattenApcConfig(getResp.ApcConfig)
	fields["storage_config"] = flattenADSFVmStorageConfig(getResp.StorageConfig)
	fields["disks"] = flattenDisk(getResp.Disks)
	fields["cd_roms"] = flattenCdRom(getResp.CdRoms)
	fields["nics"] = flattenNic(getResp.Nics)
	fields["gpus"] = flattenGpu(getResp.Gpus)
	fields["serial_ports"] = flattenSerialPort(getResp.SerialPorts)
	fields["protection_type"] = flattenProtectionType(getResp.ProtectionType)
	fields["protection_policy_state"] = flattenProtectionPolicyState(getResp.ProtectionPolicyState)

	return fields, diags
}

func setVMConfig(d *schema.ResourceData, getResp config.Vm) diag.Diagnostics {
	fields, diags := extractVMConfigFields(getResp)
	if diags.HasError() {
		return diags
	}
	for k, v := range fields {
		if k == "disks" {
			continue
		}
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(fmt.Errorf("failed setting %q: %w", k, err))
		}
	}

	if err := d.Set("source", flattenVMSourceReference(getResp.Source)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("num_sockets", getResp.NumSockets); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("num_cores_per_socket", getResp.NumCoresPerSocket); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("num_threads_per_core", getResp.NumThreadsPerCore); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("num_numa_nodes", getResp.NumNumaNodes); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("memory_size_bytes", getResp.MemorySizeBytes); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_vcpu_hard_pinning_enabled", getResp.IsVcpuHardPinningEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_cpu_passthrough_enabled", getResp.IsCpuPassthroughEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("enabled_cpu_features", flattenCPUFeature(getResp.EnabledCpuFeatures)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_memory_overcommit_enabled", getResp.IsMemoryOvercommitEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_gpu_console_enabled", getResp.IsGpuConsoleEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_cpu_hotplug_enabled", getResp.IsCpuHotplugEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_scsi_controller_enabled", getResp.IsScsiControllerEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("generation_uuid", getResp.GenerationUuid); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("bios_uuid", getResp.BiosUuid); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("categories", flattenCategoryReference(getResp.Categories)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("project", flattenProjectReference(getResp.Project)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("ownership_info", flattenOwnershipInfo(getResp.OwnershipInfo)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("host", flattenHostReference(getResp.Host)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("cluster", flattenClusterReference(getResp.Cluster)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("availability_zone", flattenAvailabilityZoneReference(getResp.AvailabilityZone)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("guest_customization", flattenGuestCustomizationParams(getResp.GuestCustomization)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("guest_tools", flattenGuestTools(getResp.GuestTools)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("hardware_clock_timezone", getResp.HardwareClockTimezone); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_branding_enabled", getResp.IsBrandingEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("boot_config", flattenOneOfVMBootConfig(getResp.BootConfig)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_vga_console_enabled", getResp.IsVgaConsoleEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("machine_type", flattenMachineType(getResp.MachineType)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("power_state", flattenPowerState(getResp.PowerState)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("vtpm_config", flattenVtpmConfig(getResp.VtpmConfig)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("is_agent_vm", getResp.IsAgentVm); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("apc_config", flattenApcConfig(getResp.ApcConfig)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("storage_config", flattenADSFVmStorageConfig(getResp.StorageConfig)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("disks", flattenDisk(getResp.Disks, d)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("cd_roms", flattenCdRom(getResp.CdRoms)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("nics", flattenNic(getResp.Nics)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("gpus", flattenGpu(getResp.Gpus)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("serial_ports", flattenSerialPort(getResp.SerialPorts)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("protection_type", flattenProtectionType(getResp.ProtectionType)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("protection_policy_state", flattenProtectionPolicyState(getResp.ProtectionPolicyState)); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
