package main

import (
	"context"
	"net/http"
	"testing"
)

func TestDetectGNOMEProxyUsesHTTPSSettings(t *testing.T) {
	values := map[string]string{
		proxySchema + "/mode":      "'manual'",
		httpProxySchema + "/host":  "'proxy-http.example'",
		httpProxySchema + "/port":  "8080",
		httpsProxySchema + "/host": "'proxy-https.example'",
		httpsProxySchema + "/port": "8443",
	}
	config, ok := detectGNOMEProxy(context.Background(), fixtureSettings(values))
	if !ok {
		t.Fatal("manual proxy was not detected")
	}
	request, _ := http.NewRequest(http.MethodGet, "https://github.com", nil)
	proxy, err := config.proxy(request)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := proxy.String(), "http://proxy-https.example:8443"; got != want {
		t.Fatalf("HTTPS proxy = %q, want %q", got, want)
	}
}

func TestDetectGNOMEProxyFallsBackToHTTPSettings(t *testing.T) {
	values := map[string]string{
		proxySchema + "/mode":      "'manual'",
		httpProxySchema + "/host":  "'proxy.example'",
		httpProxySchema + "/port":  "7890",
		httpsProxySchema + "/host": "''",
		httpsProxySchema + "/port": "0",
	}
	config, ok := detectGNOMEProxy(context.Background(), fixtureSettings(values))
	if !ok || config.https == nil {
		t.Fatal("shared manual proxy was not detected")
	}
	if got, want := config.https.String(), "http://proxy.example:7890"; got != want {
		t.Fatalf("shared HTTPS proxy = %q, want %q", got, want)
	}
}

func TestDetectGNOMEProxyRejectsAutomaticMode(t *testing.T) {
	config, ok := detectGNOMEProxy(context.Background(), fixtureSettings(map[string]string{
		proxySchema + "/mode": "'auto'",
	}))
	if ok || config.http != nil || config.https != nil {
		t.Fatal("automatic proxy mode was accepted as manual settings")
	}
}

func fixtureSettings(values map[string]string) settingsGetter {
	return func(_ context.Context, schema, key string) (string, error) {
		return values[schema+"/"+key], nil
	}
}
