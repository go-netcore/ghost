package internal

type HttpStaticFileFeature struct {
	_content string
	_web     string
}

func (t *HttpStaticFileFeature) Ctor() {}

func (t *HttpStaticFileFeature) CtorDefault(contentRootPath, webRootPath string) {
	t._content = contentRootPath
	t._web = webRootPath
}

func (t *HttpStaticFileFeature) ContentRootPath() string {
	return t._content
}

func (t *HttpStaticFileFeature) WebRootPath() string {
	return t._web
}
