package templates

import _ "embed"

type SiteData struct {
	Domain     string
	Port       string
	PhpVersion string
}

//go:embed nginx-php.conf.tmpl
var NginxPHP string

//go:embed nginx-node.conf.tmpl
var NginxNode string

//go:embed nginx-go.conf.tmpl
var NginxGo string

//go:embed nginx-static.conf.tmpl
var NginxStatic string
