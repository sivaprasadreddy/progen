package springboot

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func generateShadleafProject(t *testing.T, configure func(*ProjectConfig)) string {
	t.Helper()
	pc := DefaultProjectConfig()
	pc.Frontend = FrontendThymeleaf
	pc.ShadleafSupport = true
	if configure != nil {
		configure(&pc)
	}
	result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
	require.NoError(t, err)
	return result.ProjectDir
}

func readProjectFile(t *testing.T, projectDir, path string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(projectDir, path))
	require.NoError(t, err)
	return string(content)
}

func TestShadleafIsOfferedOnlyForThymeleaf(t *testing.T) {
	require.Contains(t, AvailableFeatures(FrontendThymeleaf), FeatureShadleafSupport)
	for _, f := range []Frontend{FrontendNone, FrontendJTE, FrontendAngular, FrontendReact, FrontendVue} {
		require.NotContains(t, AvailableFeatures(f), FeatureShadleafSupport, f)
	}

	pc := ProjectConfig{Frontend: FrontendThymeleaf}
	pc.SetFeatures([]string{FeatureShadleafSupport, FeatureHTMXSupport})
	require.True(t, pc.ShadleafEnabled())
	require.Equal(t, []string{FeatureHTMXSupport, FeatureShadleafSupport}, pc.EnabledFeatures())

	pc.Frontend = FrontendJTE
	pc.SetFeatures([]string{FeatureShadleafSupport})
	require.False(t, pc.ShadleafSupport)
}

func TestShadleafProjectUsesShadleafViewsWithoutTailwind(t *testing.T) {
	projectDir := generateShadleafProject(t, nil)
	resources := "src/main/resources/"

	for _, f := range []string{"layout/public.html", "layout/main.html", "index.html", "dashboard.html",
		"login.html", "registration.html", "error/403.html", "error/404.html", "error/500.html"} {
		content := readProjectFile(t, projectDir, resources+"templates/"+f)
		require.Contains(t, content, `xmlns:sl="https://shadleaf.dev/sl"`, f)
		require.NotContains(t, content, "tailwind", f)
		require.NotContains(t, content, "layout:decorate", f)
	}
	require.NoFileExists(t, filepath.Join(projectDir, resources+"templates/layout.html"))
	require.NoFileExists(t, filepath.Join(projectDir, resources+"static/css/styles.css"))
	require.FileExists(t, filepath.Join(projectDir, resources+"static/css/application.css"))

	public := readProjectFile(t, projectDir, resources+"templates/layout/public.html")
	require.Contains(t, public, "<sl:site-header>")
	require.Contains(t, public, "~{sl/layout :: assets}")

	main := readProjectFile(t, projectDir, resources+"templates/layout/main.html")
	require.Contains(t, main, `<sl:sidebar variant="inset" collapsible="icon">`)
	require.Contains(t, main, "<sl:sidebar-trigger/>")
	require.Contains(t, main, "<sl:user-menu/>")
	require.Contains(t, readProjectFile(t, projectDir, resources+"templates/dashboard.html"), "layout/main :: layout(")

	props := readProjectFile(t, projectDir, resources+"application.properties")
	require.Contains(t, props, "shadleaf.skin=${SHADLEAF_SKIN:vega}\n")
	require.Contains(t, props, "shadleaf.assets.variant=standalone\n")
	require.Contains(t, readProjectFile(t, projectDir, resources+"application-local.properties"),
		"shadleaf.dev.web-types-file=shadleaf.web-types.json")

	var pkg map[string]any
	require.NoError(t, json.Unmarshal([]byte(readProjectFile(t, projectDir, "package.json")), &pkg))
	require.Equal(t, "./shadleaf.web-types.json", pkg["web-types"])
	require.Contains(t, readProjectFile(t, projectDir, "shadleaf.web-types.json"), `"sl:site-header"`)
	require.NotContains(t, readProjectFile(t, projectDir, ".gitignore"), "shadleaf.web-types.json")

	agents := readProjectFile(t, projectDir, "AGENTS.md")
	require.Contains(t, agents, "## Shadleaf (Thymeleaf UI components)")
	require.Contains(t, agents, "https://shadleaf.dev/"+shadleafVersion+"/llms.txt")
	require.Contains(t, agents, "CSS: `standalone`")

	pom := readProjectFile(t, projectDir, "pom.xml")
	require.Contains(t, pom, "<artifactId>shadleaf-spring-boot-starter</artifactId>")
	require.Contains(t, pom, "<shadleaf.version>"+shadleafVersion+"</shadleaf.version>")
	require.NotContains(t, pom, "thymeleaf-layout-dialect")
	require.Contains(t, pom, "<artifactId>font-awesome</artifactId>")

	basePackageDir := "src/main/java/com/mycompany/myapp/"
	security := readProjectFile(t, projectDir, basePackageDir+"config/WebSecurityConfig.java")
	require.Contains(t, security, `"/shadleaf/**"`)
	require.Contains(t, security, `defaultSuccessUrl("/dashboard")`)
	require.Contains(t, readProjectFile(t, projectDir, basePackageDir+"users/UserController.java"), `@GetMapping("/dashboard")`)
}

func TestShadleafProjectWithGradle(t *testing.T) {
	projectDir := generateShadleafProject(t, func(pc *ProjectConfig) {
		pc.BuildTool = Gradle
		pc.HTMXSupport = true
	})

	gradle := readProjectFile(t, projectDir, "build.gradle")
	require.Contains(t, gradle, `implementation "io.github.wimdeblauwe:shadleaf-spring-boot-starter:${shadleafVersion}"`)
	require.Contains(t, gradle, `set("shadleafVersion", "`+shadleafVersion+`")`)
	require.NotContains(t, gradle, "thymeleaf-layout-dialect")
	require.Contains(t, gradle, `implementation "org.webjars:font-awesome:${fontawesomeVersion}"`)
	require.Contains(t, readProjectFile(t, projectDir, "src/main/resources/templates/layout/main.html"), "htmx.min.js")

	loaded, warnings, err := LoadConfigFile(filepath.Join(projectDir, ProjectConfigFile))
	require.NoError(t, err)
	require.Empty(t, warnings)
	require.True(t, loaded.ShadleafSupport)
}

func TestThymeleafWithoutShadleafKeepsTailwindViews(t *testing.T) {
	pc := DefaultProjectConfig()
	pc.Frontend = FrontendThymeleaf
	result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
	require.NoError(t, err)

	require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/resources/templates/layout.html"))
	require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/resources/templates/dashboard.html"))
	require.NoFileExists(t, filepath.Join(result.ProjectDir, "package.json"))
	pom := readProjectFile(t, result.ProjectDir, "pom.xml")
	require.NotContains(t, pom, "shadleaf")
	require.Contains(t, pom, "thymeleaf-layout-dialect")
	require.NotContains(t, readProjectFile(t, result.ProjectDir, "src/main/resources/application.properties"), "shadleaf")
}

func TestGenerateDropsShadleafForOtherFrontends(t *testing.T) {
	projectDir := generateShadleafProject(t, func(pc *ProjectConfig) { pc.Frontend = FrontendJTE })
	require.NoFileExists(t, filepath.Join(projectDir, "package.json"))
	require.NotContains(t, readProjectFile(t, projectDir, "pom.xml"), "shadleaf")
	loaded, _, err := LoadConfigFile(filepath.Join(projectDir, ProjectConfigFile))
	require.NoError(t, err)
	require.False(t, loaded.ShadleafSupport)
}

func TestSanitizeConfigDropsShadleafForOtherFrontends(t *testing.T) {
	pc := DefaultProjectConfig()
	pc.Frontend = FrontendReact
	pc.ShadleafSupport = true
	sanitized, warnings := SanitizeConfig(pc)
	require.False(t, sanitized.ShadleafSupport)
	require.Len(t, warnings, 1)
	require.Contains(t, warnings[0], "requires the Thymeleaf frontend")
}

func TestServerRenderedViewsServeTheDashboardAndRenderUnknownUrlsAs404(t *testing.T) {
	for _, frontend := range []Frontend{FrontendThymeleaf, FrontendJTE} {
		pc := DefaultProjectConfig()
		pc.Frontend = frontend
		result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
		require.NoError(t, err)

		basePackageDir := "src/main/java/com/mycompany/myapp/"
		require.Contains(t, readProjectFile(t, result.ProjectDir, basePackageDir+"users/UserController.java"), `@GetMapping("/dashboard")`, frontend)
		require.Contains(t, readProjectFile(t, result.ProjectDir, basePackageDir+"config/GlobalExceptionHandler.java"),
			"@ExceptionHandler(NoResourceFoundException.class)", frontend)
		security := readProjectFile(t, result.ProjectDir, basePackageDir+"config/WebSecurityConfig.java")
		require.Contains(t, security, `"/"`, frontend)
		require.Contains(t, security, `defaultSuccessUrl("/dashboard")`, frontend)
		controller := readProjectFile(t, result.ProjectDir, basePackageDir+"users/UserController.java")
		require.Contains(t, controller, `@GetMapping("/")`, frontend)
		require.Contains(t, controller, `return "redirect:/dashboard";`, frontend)
		require.Contains(t, controller, "AuthUtils.isAuthenticated()", frontend)
		require.Contains(t, readProjectFile(t, result.ProjectDir, basePackageDir+"users/AuthUtils.java"),
			"public static boolean isAuthenticated()", frontend)
		require.NotContains(t, readProjectFile(t, result.ProjectDir, basePackageDir+"config/WebMvcConfig.java"), "addViewController", frontend)
		require.Contains(t, readProjectFile(t, result.ProjectDir, "pom.xml"), "<artifactId>font-awesome</artifactId>", frontend)
	}
	pc := DefaultProjectConfig()
	pc.Frontend = FrontendJTE
	result, err := Generate(context.Background(), pc, GenerateOptions{OutputDir: t.TempDir(), SkipCodeFormat: true})
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(result.ProjectDir, "src/main/jte/dashboard.jte"))
}
