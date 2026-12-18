package main

import (
	"fmt"
	"strconv"
	"strings"
)

type INIConfig struct {
	sections map[string]map[string]string
}

func ParseINI(src string) *INIConfig {
	cfg := &INIConfig{
		sections: map[string]map[string]string{"DEFAULT": {}},
	}
	cur := "DEFAULT"
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			cur = strings.TrimSpace(line[1 : len(line)-1])
			if _, ok := cfg.sections[cur]; !ok {
				cfg.sections[cur] = make(map[string]string)
			}
			continue
		}
		eq := strings.IndexAny(line, "=:")
		if eq < 0 {
			panic("malformed INI line: " + line)
		}
		k := strings.TrimSpace(line[:eq])
		v := strings.TrimSpace(line[eq+1:])
		if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
			v = v[1 : len(v)-1]
		}
		cfg.sections[cur][k] = v
	}
	return cfg
}

func (c *INIConfig) rawGet(section, key string) (string, bool) {
	if sec, ok := c.sections[section]; ok {
		if v, ok2 := sec[key]; ok2 {
			return v, true
		}
	}
	if v, ok := c.sections["DEFAULT"][key]; ok {
		return v, true
	}
	return "", false
}

func (c *INIConfig) GetString(section, key string) string {
	return c.resolve(section, key, 0)
}

func (c *INIConfig) resolve(section, key string, depth int) string {
	if depth > 16 {
		panic("cyclic interpolation")
	}
	val, ok := c.rawGet(section, key)
	if !ok {
		panic(fmt.Sprintf("missing key %s.%s", section, key))
	}
	var out strings.Builder
	for i := 0; i < len(val); {
		if i+1 < len(val) && val[i] == '$' && val[i+1] == '{' {
			end := strings.IndexByte(val[i+2:], '}')
			if end < 0 {
				panic("unclosed interpolation")
			}
			ref := val[i+2 : i+2+end]
			targetSec, targetKey := section, ref
			if dot := strings.IndexByte(ref, '.'); dot >= 0 {
				targetSec = ref[:dot]
				targetKey = ref[dot+1:]
			}
			out.WriteString(c.resolve(targetSec, targetKey, depth+1))
			i += end + 3
			continue
		}
		out.WriteByte(val[i])
		i++
	}
	return out.String()
}

func (c *INIConfig) GetInt(section, key string) int {
	n, err := strconv.Atoi(c.GetString(section, key))
	if err != nil {
		panic(err)
	}
	return n
}

func (c *INIConfig) GetBool(section, key string) bool {
	switch strings.ToLower(c.GetString(section, key)) {
	case "true", "yes", "1", "on":
		return true
	case "false", "no", "0", "off":
		return false
	default:
		panic("invalid bool")
	}
}

func main() {
	src := `
; Global defaults
[DEFAULT]
env = prod
base_dir = /srv/${env}

[server]
host = 10.0.0.5
port = 8443
tls = yes
url = https://${host}:${port}/api

[storage]
data_dir = ${base_dir}/data
endpoint = ${server.url}/upload
`
	cfg := ParseINI(src)
	if got := cfg.GetString("server", "url"); got != "https://10.0.0.5:8443/api" {
		panic("server.url = " + got)
	}
	if got := cfg.GetInt("server", "port"); got != 8443 {
		panic(fmt.Sprintf("port = %d", got))
	}
	if !cfg.GetBool("server", "tls") {
		panic("expected tls=true")
	}
	if got := cfg.GetString("storage", "data_dir"); got != "/srv/prod/data" {
		panic("data_dir = " + got)
	}
	if got := cfg.GetString("storage", "endpoint"); got != "https://10.0.0.5:8443/api/upload" {
		panic("endpoint = " + got)
	}
	if got := cfg.GetString("storage", "env"); got != "prod" {
		panic("default fallback failed: " + got)
	}

	fmt.Println("OK: projects/p010_ini_config")
}
