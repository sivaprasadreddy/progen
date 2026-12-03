package springboot

const vueAppTitle = "Spring Boot + Vue App"

var vueFrontend = spaFrontend{
	templateDir:  "vue-frontend",
	defaultTitle: vueAppTitle,
	titleFiles: []string{
		"index.html",
		"src/config/app.ts",
	},
}

// VueConfig generates a Vue + Vite + Tailwind CSS single page application
// in the frontend/ directory, served by Spring Boot.
type VueConfig struct {
	pg projectGenerator
}

func NewVueConfig(pg projectGenerator) *VueConfig {
	return &VueConfig{pg: pg}
}

func (v VueConfig) generate(pc ProjectConfig) error {
	if !pc.VueSupport() {
		return nil
	}
	if err := generateSpaForwardController(v.pg, pc); err != nil {
		return err
	}
	return v.copyFrontend(pc)
}

func (v VueConfig) copyFrontend(pc ProjectConfig) error {
	return copySpaFrontend(v.pg, pc, vueFrontend)
}
