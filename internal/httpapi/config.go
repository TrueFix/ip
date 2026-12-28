package httpapi

import (
	"fmt"
	"github.com/TrueFix/myip/internal/config"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	UpdateOnStart                                         bool
	DocsDisabled                                          bool
	ISPFromASN                                            bool
	Listen, MetricsListen, DataDir, Provider, ProxyHeader string
	TrustedProxies                                        []netip.Prefix
	AllowedHosts                                          []string
	CORSOrigin                                            string
}

func Env(key, fallback string) string {
	return config.Env(key, fallback)
}
func LoadConfig() (Config, error) {
	r, err := config.LoadRuntime()
	if err != nil {
		return Config{}, err
	}
	c := Config{Listen: Env("LISTEN_ADDR", ":8080"), MetricsListen: Env("METRICS_ADDR", "127.0.0.1:9090"), DataDir: r.DataDir, Provider: r.Provider, ISPFromASN: r.ISPFromASN, ProxyHeader: Env("PROXY_HEADER", "X-Forwarded-For"), CORSOrigin: Env("CORS_ORIGIN", "*")}
	docs, err := strconv.ParseBool(Env("ENABLE_DOCS", "true"))
	if err != nil {
		return c, fmt.Errorf("ENABLE_DOCS must be true or false")
	}
	c.DocsDisabled = !docs
	c.UpdateOnStart, err = strconv.ParseBool(Env("UPDATE_ON_START", "true"))
	if err != nil {
		return c, fmt.Errorf("UPDATE_ON_START must be true or false")
	}
	for _, raw := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if raw = strings.TrimSpace(raw); raw != "" {
			p, err := netip.ParsePrefix(raw)
			if err != nil {
				return c, fmt.Errorf("invalid trusted proxy CIDR")
			}
			// Client IP parsing unmaps IPv4-in-IPv6 addresses. Normalize a
			// prefix wholly inside the mapped /96 to the same IPv4 space.
			if p.Addr().Is4In6() && p.Bits() >= 96 {
				p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
			}
			c.TrustedProxies = append(c.TrustedProxies, p.Masked())
		}
	}
	switch strings.ToLower(c.ProxyHeader) {
	case "x-forwarded-for", "x-real-ip", "cf-connecting-ip":
	default:
		return c, fmt.Errorf("unsupported PROXY_HEADER")
	}
	for _, host := range strings.Split(os.Getenv("ALLOWED_HOSTS"), ",") {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		if !validAuthority(host) {
			return c, fmt.Errorf("invalid ALLOWED_HOSTS authority")
		}
		c.AllowedHosts = append(c.AllowedHosts, strings.ToLower(host))
	}
	if strings.ContainsAny(c.CORSOrigin, "\r\n") {
		return c, fmt.Errorf("invalid CORS_ORIGIN")
	}
	return c, nil
}
