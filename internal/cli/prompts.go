package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"github.com/charmbracelet/x/term"
	sb "github.com/sivaprasadreddy/progen/internal/generators/springboot"
)

// minColumnsWidth is the terminal width needed to show the three question groups side by side.
// Narrower terminals show one group per page.
const minColumnsWidth = 120

// promptState holds the answers while the form runs. Features and AI models are kept apart
// from the ProjectConfig because they are applied to it only after the form completes.
type promptState struct {
	config   sb.ProjectConfig
	features []string
	aiModels []sb.AIModelProvider
	generate bool
}

// getAnswers collects the project configuration through an interactive terminal form.
// All questions belong to one form, so users can move back and forth between them
// (tab / shift+tab) and review the answers before generating.
// It returns huh.ErrUserAborted when the user cancels.
func getAnswers() (sb.ProjectConfig, error) {
	state := &promptState{
		config: sb.ProjectConfig{
			Frontend:        sb.FrontendNone,
			AppName:         "myapp",
			GroupID:         "com.mycompany",
			ArtifactID:      "myapp",
			AppVersion:      "1.0.0",
			BuildTool:       sb.Maven,
			PersistenceType: sb.SpringDataJPA,
			DbType:          sb.PostgreSQL,
			DbMigrationTool: sb.Flyway,
			TaskRunner:      sb.TaskRunnerMise,
		},
	}

	// Choosing "Edit answers" on the review step reopens the form with the answers kept.
	for {
		state.generate = true
		if err := newForm(state).Run(); err != nil {
			return sb.ProjectConfig{}, err
		}
		if state.generate {
			break
		}
	}

	answers := state.config
	if strings.TrimSpace(answers.BasePackage) == "" {
		answers.BasePackage = sb.DeriveBasePackage(answers.GroupID, answers.ArtifactID)
	}
	answers.SetFeatures(state.features)
	answers.SpringAIModels = sb.NormalizeAIModels(state.aiModels)
	return answers, nil
}

// newForm builds the form: Project, Build & Data and Features groups, followed by a review step.
func newForm(state *promptState) *huh.Form {
	cfg := &state.config
	choices := sb.Choices()

	project := huh.NewGroup(
		huh.NewInput().
			Title("Application Name").
			Placeholder("boot-demo").
			Validate(validateNewAppDir).
			Value(&cfg.AppName),

		huh.NewInput().
			Title("GroupId").
			Placeholder("com.mycompany").
			Validate(required("GroupId is required")).
			Value(&cfg.GroupID),

		huh.NewInput().
			Title("ArtifactId").
			Placeholder("boot-demo").
			Validate(required("ArtifactId is required")).
			Value(&cfg.ArtifactID),

		// Left empty, the package is derived from the GroupId and ArtifactId (shown as placeholder).
		huh.NewInput().
			Title("Package Name").
			Description("Leave empty to use the suggested package.").
			PlaceholderFunc(func() string {
				return sb.DeriveBasePackage(cfg.GroupID, cfg.ArtifactID)
			}, []*string{&cfg.GroupID, &cfg.ArtifactID}).
			Value(&cfg.BasePackage),

		huh.NewInput().
			Title("Application Version").
			Placeholder("1.0.0").
			Validate(required("application version is required")).
			Value(&cfg.AppVersion),
	).Title("Project")

	buildAndData := huh.NewGroup(
		huh.NewSelect[sb.BuildTool]().
			Title("Build Tool").
			Options(toOptions(choices.BuildTools, cfg.BuildTool)...).
			Value(&cfg.BuildTool),

		huh.NewSelect[sb.PersistenceType]().
			Title("Persistence").
			Options(toOptions(choices.PersistenceTypes, cfg.PersistenceType)...).
			Value(&cfg.PersistenceType),

		huh.NewSelect[sb.DatabaseType]().
			Title("Database").
			Options(toOptions(choices.DatabaseTypes, cfg.DbType)...).
			Value(&cfg.DbType),

		huh.NewSelect[sb.DbMigrationTool]().
			Title("Database Migration Tool").
			Options(toOptions(choices.DbMigrationTools, cfg.DbMigrationTool)...).
			Value(&cfg.DbMigrationTool),

		huh.NewSelect[sb.TaskRunner]().
			Title("Task Runner").
			Options(toOptions(choices.TaskRunners, cfg.TaskRunner)...).
			Value(&cfg.TaskRunner),
	).Title("Build & Data")

	features := huh.NewGroup(
		huh.NewSelect[sb.Frontend]().
			Title("Frontend").
			Options(toOptions(choices.Frontends, cfg.Frontend)...).
			Value(&cfg.Frontend),

		// Options depend on the selected frontend (HTMX only applies to server-rendered views),
		// so they are recomputed whenever the frontend changes. OptionsFunc only runs while the
		// group is focused, so Options seeds them for the side-by-side layout's first render.
		huh.NewMultiSelect[string]().
			Title("Features").
			OptionsFunc(func() []huh.Option[string] { return featureOptions(state) }, &cfg.Frontend).
			Height(len(sb.AvailableFeatures(sb.FrontendThymeleaf))+1).
			Value(&state.features).
			Options(featureOptions(state)...),

		huh.NewMultiSelect[sb.AIModelProvider]().
			Title("Spring AI Models (optional)").
			Options(aiModelOptions(choices.SpringAIModels, state.aiModels)...).
			Height(len(choices.SpringAIModels)+1).
			Value(&state.aiModels),
	).Title("Features")

	review := huh.NewGroup(
		huh.NewNote().
			DescriptionFunc(func() string { return summary(state, choices) },
				[]any{cfg, &state.features, &state.aiModels}),

		huh.NewConfirm().
			Title("Generate the project?").
			Affirmative("Generate").
			Negative("Edit answers").
			Value(&state.generate),
	).Title("Review")

	return huh.NewForm(project, buildAndData, features, review).
		WithLayout(formLayout())
}

// formLayout shows the three question groups side by side when the terminal is wide
// enough (the review step then gets its own page), and one group per page otherwise.
func formLayout() huh.Layout {
	width, _, err := term.GetSize(os.Stdout.Fd())
	if err != nil || width < minColumnsWidth {
		return huh.LayoutDefault
	}
	return huh.LayoutColumns(3)
}

// summary renders the current answers for the review step.
func summary(state *promptState, choices sb.ConfigChoices) string {
	cfg := state.config
	pkg := cfg.BasePackage
	if strings.TrimSpace(pkg) == "" {
		pkg = sb.DeriveBasePackage(cfg.GroupID, cfg.ArtifactID)
	}

	features := sb.ProjectConfig{Frontend: cfg.Frontend}
	features.SetFeatures(state.features)

	aiModels := make([]string, 0, len(state.aiModels))
	for _, m := range sb.NormalizeAIModels(state.aiModels) {
		aiModels = append(aiModels, label(choices.SpringAIModels, m))
	}

	rows := [][2]string{
		{"Application Name", cfg.AppName},
		{"GroupId", cfg.GroupID},
		{"ArtifactId", cfg.ArtifactID},
		{"Package Name", pkg},
		{"Version", cfg.AppVersion},
		{"Build Tool", label(choices.BuildTools, cfg.BuildTool)},
		{"Persistence", label(choices.PersistenceTypes, cfg.PersistenceType)},
		{"Database", label(choices.DatabaseTypes, cfg.DbType)},
		{"Migration Tool", label(choices.DbMigrationTools, cfg.DbMigrationTool)},
		{"Task Runner", label(choices.TaskRunners, cfg.TaskRunner)},
		{"Frontend", label(choices.Frontends, cfg.Frontend)},
		{"Features", orNone(features.EnabledFeatures())},
		{"Spring AI Models", orNone(aiModels)},
	}

	var b strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&b, "%-18s %s\n", r[0]+":", r[1])
	}
	b.WriteString("\nshift+tab to go back and change an answer.")
	return b.String()
}

func orNone(values []string) string {
	if len(values) == 0 {
		return "None"
	}
	return strings.Join(values, ", ")
}

// label returns the display label of the choice with the given value.
func label[T ~string](choices []sb.Choice, value T) string {
	for _, c := range choices {
		if c.Value == string(value) {
			return c.Label
		}
	}
	return string(value)
}

// toOptions converts library choices into huh options, pre-selecting the current value.
func toOptions[T ~string](choices []sb.Choice, current T) []huh.Option[T] {
	opts := make([]huh.Option[T], 0, len(choices))
	for _, c := range choices {
		opts = append(opts, huh.NewOption(c.Label, T(c.Value)).Selected(T(c.Value) == current))
	}
	return opts
}

// featureOptions lists the features available for the selected frontend, pre-selecting the chosen ones.
func featureOptions(state *promptState) []huh.Option[string] {
	available := sb.AvailableFeatures(state.config.Frontend)
	opts := make([]huh.Option[string], 0, len(available))
	for _, f := range available {
		opts = append(opts, huh.NewOption(f, f).Selected(slices.Contains(state.features, f)))
	}
	return opts
}

// aiModelOptions converts the Spring AI model choices into huh options, pre-selecting the chosen ones.
func aiModelOptions(choices []sb.Choice, selected []sb.AIModelProvider) []huh.Option[sb.AIModelProvider] {
	opts := make([]huh.Option[sb.AIModelProvider], 0, len(choices))
	for _, c := range choices {
		v := sb.AIModelProvider(c.Value)
		opts = append(opts, huh.NewOption(c.Label, v).Selected(slices.Contains(selected, v)))
	}
	return opts
}

func required(msg string) func(string) error {
	return func(str string) error {
		if str == "" {
			return errors.New(msg)
		}
		return nil
	}
}

// validateNewAppDir checks the application name and that no directory with that
// name exists in the working directory, where the CLI generates the project.
func validateNewAppDir(name string) error {
	if err := sb.ValidateAppName(name); err != nil {
		return err
	}
	if stat, err := os.Stat(name); err == nil && stat.IsDir() {
		return fmt.Errorf("a directory with name '%s' already exists", name)
	}
	return nil
}
