package aruba

import (
	"testing"
)

func TestURIFactory(t *testing.T) {
	r := URI("/projects/p/network/vpcs/v")
	if got := r.URI(); got != "/projects/p/network/vpcs/v" {
		t.Errorf("URI() = %q, want %q", got, "/projects/p/network/vpcs/v")
	}
	if got := r.ID(); got != "" {
		t.Errorf("ID() = %q, want empty string", got)
	}
}

func TestParseURIIDs(t *testing.T) {
	cases := []struct {
		uri  string
		want map[string]string
	}{
		{
			uri:  "/projects/p",
			want: map[string]string{"projects": "p"},
		},
		{
			uri:  "/projects/p/network/vpcs/v",
			want: map[string]string{"projects": "p", "vpcs": "v"},
		},
		{
			uri:  "/projects/p/providers/Aruba.Network/vpcs/v/securityGroups/s",
			want: map[string]string{"projects": "p", "providers": "Aruba.Network", "vpcs": "v", "securityGroups": "s"},
		},
		{
			uri:  "/projects/p/providers/Aruba.Network/vpcs/v/securityGroups/s/securityRules/r",
			want: map[string]string{"projects": "p", "providers": "Aruba.Network", "vpcs": "v", "securityGroups": "s", "securityRules": "r"},
		},
		{
			uri:  "/projects/p/providers/Aruba.Network/vpcs/v/vpcPeerings/pr",
			want: map[string]string{"projects": "p", "providers": "Aruba.Network", "vpcs": "v", "vpcPeerings": "pr"},
		},
		{
			uri:  "/projects/p/providers/Aruba.Network/vpcs/v/vpcPeerings/pr/routes/r",
			want: map[string]string{"projects": "p", "providers": "Aruba.Network", "vpcs": "v", "vpcPeerings": "pr", "routes": "r"},
		},
		{
			uri:  "/projects/p/providers/Aruba.Network/vpnTunnels/t",
			want: map[string]string{"projects": "p", "providers": "Aruba.Network", "vpnTunnels": "t"},
		},
		{
			uri:  "/projects/p/database/dbaas/d/databases/db",
			want: map[string]string{"projects": "p", "dbaas": "d", "databases": "db"},
		},
		{
			uri:  "/projects/p/storage/backups/b",
			want: map[string]string{"projects": "p", "backups": "b"},
		},
		{
			uri:  "/projects/p/security/kms/k",
			want: map[string]string{"projects": "p", "kms": "k"},
		},
		{
			uri:  "",
			want: map[string]string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.uri, func(t *testing.T) {
			got := parseURIIDs(tc.uri)
			for k, v := range tc.want {
				if got[k] != v {
					t.Errorf("parseURIIDs(%q)[%q] = %q, want %q", tc.uri, k, got[k], v)
				}
			}
			for k := range got {
				if _, ok := tc.want[k]; !ok {
					t.Errorf("parseURIIDs(%q) unexpected key %q", tc.uri, k)
				}
			}
		})
	}
}

// missingSegmentReturnsEmpty verifies that a URI lacking an expected segment returns an empty entry.
func TestParseURIIDsMissingSegment(t *testing.T) {
	got := parseURIIDs("/projects/p/network/vpcs/v")
	if _, ok := got["securityGroups"]; ok {
		t.Error("expected no securityGroups key in map")
	}
	if got["vpcs"] != "v" {
		t.Errorf("vpcs = %q, want %q", got["vpcs"], "v")
	}
}

func TestRefConstructors_URIs(t *testing.T) {
	tests := []struct {
		name string
		ref  Ref
		want string
	}{
		{"ProjectRef", ProjectRef("p-1"), "/projects/p-1"},
		{"CloudServerRef", CloudServerRef("p-1", "cs-1"), "/projects/p-1/providers/Aruba.Compute/cloudServers/cs-1"},
		{"KeyPairRef", KeyPairRef("p-1", "kp-1"), "/projects/p-1/providers/Aruba.Compute/keyPairs/kp-1"},
		{"BlockStorageRef", BlockStorageRef("p-1", "bs-1"), "/projects/p-1/providers/Aruba.Storage/blockStorages/bs-1"},
		{"SnapshotRef", SnapshotRef("p-1", "sn-1"), "/projects/p-1/providers/Aruba.Storage/snapshots/sn-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ref.URI(); got != tt.want {
				t.Errorf("URI() = %q, want %q", got, tt.want)
			}
		})
	}
}

// The refs must be accepted by the adapters, which resolve the IDs from the URI.
func TestRefConstructors_ResolveIDs(t *testing.T) {
	if pid, err := projectIDFromRef(ProjectRef("p-1")); err != nil || pid != "p-1" {
		t.Errorf("projectIDFromRef = %q, %v", pid, err)
	}
	if pid, id, err := cloudServerIDsFromRef(CloudServerRef("p-1", "cs-1")); err != nil || pid != "p-1" || id != "cs-1" {
		t.Errorf("cloudServerIDsFromRef = %q, %q, %v", pid, id, err)
	}
	if pid, id, err := keyPairIDsFromRef(KeyPairRef("p-1", "kp-1")); err != nil || pid != "p-1" || id != "kp-1" {
		t.Errorf("keyPairIDsFromRef = %q, %q, %v", pid, id, err)
	}
	if pid, id, err := blockStorageIDsFromRef(BlockStorageRef("p-1", "bs-1")); err != nil || pid != "p-1" || id != "bs-1" {
		t.Errorf("blockStorageIDsFromRef = %q, %q, %v", pid, id, err)
	}
	if pid, id, err := snapshotIDsFromRef(SnapshotRef("p-1", "sn-1")); err != nil || pid != "p-1" || id != "sn-1" {
		t.Errorf("snapshotIDsFromRef = %q, %q, %v", pid, id, err)
	}
}

func TestIDFromURI(t *testing.T) {
	tests := []struct {
		uri, resourceType, want string
	}{
		{"/projects/p-1/providers/Aruba.Storage/blockStorages/bs-1", "blockStorages", "bs-1"},
		{"/projects/p-1/providers/Aruba.Storage/blockStorages/bs-1", "projects", "p-1"},
		{"/projects/p-1/providers/Aruba.Network/vpcs/v-1/subnets/sn-1", "vpcs", "v-1"},
		{"/projects/p-1/providers/Aruba.Network/vpcs/v-1/subnets/sn-1", "subnets", "sn-1"},
		{"/projects/p-1/providers/Aruba.Compute/cloudServers/cs-1", "blockStorages", ""},
		{"/projects/p-1/providers/Aruba.Compute/cloudServers", "cloudServers", ""},
		{"", "cloudServers", ""},
	}
	for _, tt := range tests {
		if got := IDFromURI(tt.uri, tt.resourceType); got != tt.want {
			t.Errorf("IDFromURI(%q, %q) = %q, want %q", tt.uri, tt.resourceType, got, tt.want)
		}
	}
}
