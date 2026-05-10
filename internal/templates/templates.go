package templates

type Template struct {
	Name string
	URL  string
	Path string
}

var Starter = Template{
	Name: "starter",
	URL:  "https://github.com/atpugvaraa/swiftjs-templates/archive/refs/tags/v0.1.0.tar.gz",
	Path: "starter",
}