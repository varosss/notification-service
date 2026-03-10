package port

type TemplateRepo interface {
	Render(channel, tmplName string, data map[string]interface{}) (string, error)
}
