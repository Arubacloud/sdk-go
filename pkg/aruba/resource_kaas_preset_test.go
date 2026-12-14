package aruba

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestKaaS_WithPresetNetworking(t *testing.T) {
	k := NewKaaS().WithPresetNetworking()
	if !k.PresetNetworking() {
		t.Error("PresetNetworking() = false, want true")
	}
	req := k.RawRequest()
	if req.Properties.Preset == nil || !*req.Properties.Preset {
		t.Errorf("Preset = %v, want &true", req.Properties.Preset)
	}
}

func TestKaaS_WithoutPresetNetworking_SendsFalse(t *testing.T) {
	k := NewKaaS().WithoutPresetNetworking()
	if k.PresetNetworking() {
		t.Error("PresetNetworking() = true, want false")
	}
	body, err := json.Marshal(k.RawRequest())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"preset":false`) {
		t.Errorf("request body %s does not contain \"preset\":false", body)
	}
}

func TestKaaS_PresetUnset_OmitsField(t *testing.T) {
	body, err := json.Marshal(NewKaaS().RawRequest())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), `"preset"`) {
		t.Errorf("request body %s should not contain preset when unset", body)
	}
}

func TestKaaS_FromResponse_HydratesPreset(t *testing.T) {
	resp := kaasTestResponse("my-cluster")
	resp.Properties.Preset = true
	k := &KaaS{}
	k.fromResponse(resp)
	if !k.PresetNetworking() {
		t.Error("PresetNetworking() = false after a response with preset=true")
	}

	resp.Properties.Preset = false
	k.fromResponse(resp)
	if k.PresetNetworking() {
		t.Error("PresetNetworking() = true after a response with preset=false")
	}
}

func TestKaaSClientAdapter_Create_PresetNetworking(t *testing.T) {
	var raw map[string]any
	adapter := buildKaaSTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, kaasSuccessBody)
	})

	k := NewKaaS().
		InProject(URI("/projects/p")).
		Named("my-cluster").
		InRegion(RegionITBGBergamo).
		WithPresetNetworking().
		WithKubernetesVersion("1.32.3").
		WithNodePools(NewNodePool().
			Named("pool-1").WithCount(3).OfInstance(NodePoolInstanceK4A8).InZone(ZoneITBG1))

	if _, err := adapter.Create(context.Background(), k); err != nil {
		t.Fatalf("Create error: %v", err)
	}
	props, _ := raw["properties"].(map[string]any)
	if props["preset"] != true {
		t.Errorf("properties.preset = %v, want true", props["preset"])
	}
}

func TestKaaSClientAdapter_Create_PresetWithVPCOrSubnet_Fails(t *testing.T) {
	cases := map[string]*KaaS{
		"vpc":    NewKaaS().WithVPC(URI("/projects/p/providers/Aruba.Network/vpcs/vpc-1")).WithPresetNetworking(),
		"subnet": NewKaaS().WithPresetNetworking().WithSubnet(URI("/projects/p/providers/Aruba.Network/vpcs/vpc-1/subnets/sn-1")),
	}
	for name, k := range cases {
		t.Run(name, func(t *testing.T) {
			calls := 0
			adapter := buildKaaSTestAdapter(t, func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.WriteHeader(http.StatusCreated)
			})
			_, err := adapter.Create(context.Background(), k.InProject(URI("/projects/p")).Named("x"))
			if err == nil || !strings.Contains(err.Error(), "WithPresetNetworking") {
				t.Fatalf("Create error = %v, want a WithPresetNetworking conflict", err)
			}
			if calls != 0 {
				t.Error("no HTTP call should be made")
			}
		})
	}
}
