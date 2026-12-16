package ndb

import (
	"context"
	"fmt"
	"net/url"

	era "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/era"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// This file holds helpers that resolve NDB entity names to their IDs.
// They take the era.Service interface so any NDB resource can reuse them
// and they can be unit tested with a fake service.

// resolveDBServerID returns the ID of a database server VM.
// If name is empty the given id is returned unchanged, otherwise the id is looked up by name.
func resolveDBServerID(ctx context.Context, svc era.Service, id, name string) (string, error) {
	if name == "" {
		return id, nil
	}

	resp, err := svc.GetDBServerVM(ctx, &era.DBServerFilterRequest{Name: utils.StringPtr(url.PathEscape(name))})
	if err != nil {
		return "", fmt.Errorf("unable to find database server with name %q: %w", name, err)
	}
	if resp == nil || utils.StringValue(resp.ID) == "" {
		return "", fmt.Errorf("database server with name %q not found", name)
	}
	return utils.StringValue(resp.ID), nil
}

// resolveClusterIDs returns the cluster IDs for the given ids and names.
// If no names are given the ids are returned unchanged, otherwise every name is looked up.
func resolveClusterIDs(ctx context.Context, svc era.Service, ids, names []string) ([]string, error) {
	if len(names) == 0 {
		return ids, nil
	}

	out := make([]string, 0, len(names))
	for _, name := range names {
		resp, err := svc.GetCluster(ctx, "", url.PathEscape(name))
		if err != nil {
			return nil, fmt.Errorf("unable to find cluster with name %q: %w", name, err)
		}
		if resp == nil || utils.StringValue(resp.ID) == "" {
			return nil, fmt.Errorf("cluster with name %q not found", name)
		}
		out = append(out, utils.StringValue(resp.ID))
	}
	return out, nil
}

// resolveClusterName returns the name of the cluster with the given id.
func resolveClusterName(ctx context.Context, svc era.Service, id string) (string, error) {
	resp, err := svc.GetCluster(ctx, id, "")
	if err != nil {
		return "", fmt.Errorf("unable to find cluster with id %q: %w", id, err)
	}
	if resp == nil || utils.StringValue(resp.Uniquename) == "" {
		return "", fmt.Errorf("cluster with id %q not found", id)
	}
	return utils.StringValue(resp.Uniquename), nil
}

// interfaceListToStrings converts a Terraform list of strings to a []string.
func interfaceListToStrings(in interface{}) []string {
	list, ok := in.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, v := range list {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// resolveSoftwareEngineBlock resolves source_dbserver_name of an engine block
// (postgres_database, sqlserver_database) and stores the ID in source_dbserver_id.
func resolveSoftwareEngineBlock(ctx context.Context, svc era.Service, block interface{}) error {
	list, ok := block.([]interface{})
	if !ok || len(list) == 0 {
		return nil
	}
	engine, ok := list[0].(map[string]interface{})
	if !ok {
		return nil
	}

	name, _ := engine["source_dbserver_name"].(string)
	if name == "" {
		return nil
	}
	id, _ := engine["source_dbserver_id"].(string)

	resolved, err := resolveDBServerID(ctx, svc, id, name)
	if err != nil {
		return err
	}
	engine["source_dbserver_id"] = resolved
	return nil
}

// deepCopyValue copies the maps and slices returned by d.Get. The resolve and overlay helpers
// write resolved ids and passwords into these maps, and d.Get can hand out values that are
// cached by the SDK, so writing into them directly would leak the resolved values into the state.
func deepCopyValue(in interface{}) interface{} {
	switch v := in.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(v))
		for k, e := range v {
			out[k] = deepCopyValue(e)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(v))
		for i, e := range v {
			out[i] = deepCopyValue(e)
		}
		return out
	default:
		return in
	}
}
