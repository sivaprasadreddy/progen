package springboot

type ThymeleafConfig struct {
	pg projectGenerator
}

func NewThymeleafConfig(pg projectGenerator) *ThymeleafConfig {
	return &ThymeleafConfig{pg: pg}
}

func (t ThymeleafConfig) generate(pc ProjectConfig) error {
	if !pc.ThymeleafSupport() {
		return nil
	}
	if pc.ShadleafEnabled() {
		return t.createShadleafFiles(pc)
	}
	if err := t.createSrcMainResources(pc); err != nil {
		return err
	}
	return nil
}

func (t ThymeleafConfig) createSrcMainResources(pc ProjectConfig) error {
	templateMap := map[string]string{
		"static/css/styles.css":            "static/css/styles.css",
		"templates/index.html.tmpl":        "templates/index.html",
		"templates/dashboard.html.tmpl":    "templates/dashboard.html",
		"templates/layout.html.tmpl":       "templates/layout.html",
		"templates/error/404.html.tmpl":    "templates/error/404.html",
		"templates/error/500.html.tmpl":    "templates/error/500.html",
		"templates/login.html.tmpl":        "templates/login.html",
		"templates/registration.html.tmpl": "templates/registration.html",
		"templates/error/403.html.tmpl":    "templates/error/403.html",
	}

	for tmpl, filePath := range templateMap {
		err := t.pg.executeTemplate(pc, srcMainResourcesPath+tmpl, srcMainResourcesPath+filePath)
		if err != nil {
			return err
		}
	}
	return nil
}

// shadleafTemplatesDir holds the Thymeleaf views built with Shadleaf components
// and without Tailwind CSS, used instead of the default views when Shadleaf is enabled.
const shadleafTemplatesDir = "shadleaf/"

// createShadleafFiles generates the Shadleaf views: a public layout with a site header,
// a main layout with a sidebar that collapses to icons, the pages using them, the
// application's stylesheet, the shadleaf.web-types.json file, and a package.json pointing IntelliJ IDEA and WebStorm at
// the web-types file the application writes for completing Shadleaf's sl:* tags.
func (t ThymeleafConfig) createShadleafFiles(pc ProjectConfig) error {
	templateMap := map[string]string{
		"static/css/application.css":        "static/css/application.css",
		"templates/layout/public.html.tmpl": "templates/layout/public.html",
		"templates/layout/main.html.tmpl":   "templates/layout/main.html",
		"templates/index.html.tmpl":         "templates/index.html",
		"templates/dashboard.html.tmpl":     "templates/dashboard.html",
		"templates/login.html.tmpl":         "templates/login.html",
		"templates/registration.html.tmpl":  "templates/registration.html",
		"templates/error/403.html.tmpl":     "templates/error/403.html",
		"templates/error/404.html.tmpl":     "templates/error/404.html",
		"templates/error/500.html.tmpl":     "templates/error/500.html",
	}

	for tmpl, filePath := range templateMap {
		err := t.pg.executeTemplate(pc, shadleafTemplatesDir+tmpl, srcMainResourcesPath+filePath)
		if err != nil {
			return err
		}
	}
	if err := t.pg.copyTemplateFile(pc, shadleafTemplatesDir+"shadleaf.web-types.json", "shadleaf.web-types.json"); err != nil {
		return err
	}
	return t.pg.executeTemplate(pc, shadleafTemplatesDir+"package.json.tmpl", "package.json")
}
