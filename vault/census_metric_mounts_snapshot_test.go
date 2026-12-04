// Copyright IBM Corp. 2016, 2025
// SPDX-License-Identifier: BUSL-1.1

package vault

import (
	"testing"

	"github.com/hashicorp/vault/internalshared/namespace"
	"github.com/stretchr/testify/require"
)

// TestSnapshotMountEntry_CopiesCollectorFields verifies that the snapshot carries every
// field the metric collectors read, including the plugin name used for legacy plugin
// mounts and the KV version option.
func TestSnapshotMountEntry_CopiesCollectorFields(t *testing.T) {
	ns := &namespace.Namespace{ID: "root", Path: ""}
	src := &MountEntry{
		Table:            mountTableType,
		Path:             "kv/",
		Type:             "kv",
		UUID:             "uuid-1",
		BackendAwareUUID: "backend-1",
		Accessor:         "kv_12345678",
		Config:           MountConfig{PluginName: "legacy-plugin"},
		Options:          map[string]string{"version": "2"},
		Local:            true,
		NamespaceID:      ns.ID,
		namespace:        ns,
		Version:          "v1.2.3",
		RunningVersion:   "v1.2.4",
		RunningSha256:    "deadbeef",
	}

	snap := snapshotMountEntry(src)

	require.Equal(t, src.Table, snap.Table)
	require.Equal(t, src.Path, snap.Path)
	require.Equal(t, src.Type, snap.Type)
	require.Equal(t, src.UUID, snap.UUID)
	require.Equal(t, src.BackendAwareUUID, snap.BackendAwareUUID)
	require.Equal(t, src.Accessor, snap.Accessor)
	require.Equal(t, src.Config, snap.Config)
	require.Equal(t, src.Options, snap.Options)
	require.Equal(t, src.Local, snap.Local)
	require.Equal(t, src.NamespaceID, snap.NamespaceID)
	require.Same(t, src.namespace, snap.namespace)
	require.Equal(t, src.Version, snap.Version)
	require.Equal(t, src.RunningVersion, snap.RunningVersion)
	require.Equal(t, src.RunningSha256, snap.RunningSha256)
	require.True(t, snap.IsExternalPlugin())
	require.Equal(t, "2", getKVMountMetadata(snap).Version)

	// Legacy plugin mounts resolve their engine name from Config.PluginName.
	legacy := snapshotMountEntry(&MountEntry{
		Type:   mountTypePlugin,
		Config: MountConfig{PluginName: "legacy-plugin"},
	})
	require.Equal(t, "legacy-plugin", getAdjustedPluginType(legacy))
}

// TestSnapshotMountEntry_IndependentOfSource verifies that mutations made to the live
// entry after the snapshot is taken, as remount and tune operations do under
// mountsLock, are not visible to the snapshot.
func TestSnapshotMountEntry_IndependentOfSource(t *testing.T) {
	src := &MountEntry{
		Path:           "kv/",
		Type:           "kv",
		Accessor:       "kv_12345678",
		Options:        map[string]string{"version": "2"},
		NamespaceID:    "root",
		namespace:      &namespace.Namespace{ID: "root", Path: ""},
		RunningVersion: "v1.0.0",
	}

	snap := snapshotMountEntry(src)

	// Simulate remount and tune mutating the live entry.
	src.Path = "moved/"
	src.NamespaceID = "other"
	src.namespace = &namespace.Namespace{ID: "other", Path: "team/"}
	src.Options["version"] = "1"
	src.Options["added"] = "yes"
	src.RunningVersion = "v2.0.0"
	src.Tainted = true

	require.Equal(t, "kv/", snap.Path)
	require.Equal(t, "root", snap.NamespaceID)
	require.Equal(t, "", snap.namespace.Path)
	require.Equal(t, "2", snap.Options["version"])
	require.NotContains(t, snap.Options, "added")
	require.Equal(t, "v1.0.0", snap.RunningVersion)
}
