package main

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	proxySchema      = "org.gnome.system.proxy"
	httpProxySchema  = "org.gnome.system.proxy.http"
	httpsProxySchema = "org.gnome.system.proxy.https"
)

type desktopProxyConfig struct {
	http  *url.URL
	https *url.URL
}

type settingsGetter func(context.Context, string, string) (string, error)

func detectDesktopProxy() (desktopProxyConfig, bool) {
	if proxyEnvironmentConfigured() {
		return desktopProxyConfig{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return detectGNOMEProxy(ctx, readGSettings)
}

func proxyEnvironmentConfigured() bool {
	for _, name := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if strings.TrimSpace(os.Getenv(name)) != "" {
			return true
		}
	}
	return false
}

func detectGNOMEProxy(ctx context.Context, get settingsGetter) (desktopProxyConfig, bool) {
	mode, err := get(ctx, proxySchema, "mode")
	if err != nil || unquoteGSettings(mode) != "manual" {
		return desktopProxyConfig{}, false
	}

	httpProxy := readProxyEndpoint(ctx, get, httpProxySchema)
	httpsProxy := readProxyEndpoint(ctx, get, httpsProxySchema)
	if httpsProxy == nil {
		httpsProxy = httpProxy
	}
	if httpProxy == nil && httpsProxy == nil {
		return desktopProxyConfig{}, false
	}
	return desktopProxyConfig{http: httpProxy, https: httpsProxy}, true
}

func readProxyEndpoint(ctx context.Context, get settingsGetter, schema string) *url.URL {
	hostValue, err := get(ctx, schema, "host")
	if err != nil {
		return nil
	}
	host := strings.TrimSpace(unquoteGSettings(hostValue))
	if host == "" || strings.ContainsAny(host, "/@?#") {
		return nil
	}
	portValue, err := get(ctx, schema, "port")
	if err != nil {
		return nil
	}
	port, err := strconv.Atoi(strings.TrimSpace(portValue))
	if err != nil || port < 1 || port > 65535 {
		return nil
	}
	endpoint, err := url.Parse("http://" + net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return nil
	}
	return endpoint
}

func unquoteGSettings(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return strings.ReplaceAll(value[1:len(value)-1], "\\'", "'")
	}
	return value
}

func readGSettings(ctx context.Context, schema, key string) (string, error) {
	output, err := exec.CommandContext(ctx, "gsettings", "get", schema, key).Output()
	return strings.TrimSpace(string(output)), err
}

func (config desktopProxyConfig) environment() []string {
	var environment []string
	if config.http != nil {
		environment = append(environment, "HTTP_PROXY="+config.http.String(), "http_proxy="+config.http.String())
	}
	if config.https != nil {
		environment = append(environment, "HTTPS_PROXY="+config.https.String(), "https_proxy="+config.https.String())
	}
	return environment
}

func (config desktopProxyConfig) proxy(request *http.Request) (*url.URL, error) {
	if request.URL.Scheme == "https" && config.https != nil {
		return config.https, nil
	}
	if request.URL.Scheme == "http" && config.http != nil {
		return config.http, nil
	}
	return nil, nil
}
