package backend_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

func TestRegistryNamedPools(t *testing.T) {
	registry := backend.NewRegistry()
	api := backend.NewPool()
	assets := backend.NewPool()

	if !registry.Add("api", api) || !registry.Add("assets", assets) {
		t.Fatal("could not register pools with distinct names")
	}
	if registry.Add("api", assets) {
		t.Fatal("registered a second pool under an existing name")
	}
	if pool, found := registry.Get("api"); !found || pool != api {
		t.Fatal("duplicate registration changed the api pool")
	}

	if !registry.Delete("api") {
		t.Fatal("could not delete the api pool")
	}
	if _, found := registry.Get("api"); found {
		t.Error("api pool is still registered after deletion")
	}
	if pool, found := registry.Get("assets"); !found || pool != assets {
		t.Error("deleting api changed the assets pool")
	}
}

func TestRegistryPoolsSnapshot(t *testing.T) {
	var registry backend.Registry
	pool := backend.NewPool()
	if !registry.Add("api", pool) {
		t.Fatal("could not register the api pool")
	}

	pools := registry.Pools()
	if pools["api"] != pool {
		t.Fatal("snapshot is missing the api pool")
	}
	delete(pools, "api")
	if count := registry.Count(); count != 1 {
		t.Errorf("editing the snapshot changed the registry count to %d", count)
	}
}
