package resolver

const (
	categoryConfigPath     = "config/categories.json"
	experienceConfigPath   = "config/experiences.json"
	workingModelConfigPath = "config/working_models.json"
	sourceConfigPath       = "config/sources.json"
)

type JobDataResolver struct {
	CategoryResolver     *CategoryResolver
	ExperienceResolver   *ExperienceResolver
	WorkingModelResolver *WorkingModelResolver
	SourceResolver       *SourceResolver
}

func NewJobDataResolver() (*JobDataResolver, error) {
	categoryConfig, err := LoadCategoryConfig(categoryConfigPath)
	if err != nil {
		return nil, err
	}

	experienceConfig, err := LoadExperienceConfig(experienceConfigPath)
	if err != nil {
		return nil, err
	}

	workingModelConfig, err := LoadWorkingModelConfig(workingModelConfigPath)
	if err != nil {
		return nil, err
	}

	sourceConfig, err := LoadSourceConfig(sourceConfigPath)
	if err != nil {
		return nil, err
	}

	return &JobDataResolver{
		CategoryResolver:     NewCategoryResolver(categoryConfig),
		ExperienceResolver:   NewExperienceResolver(experienceConfig),
		WorkingModelResolver: NewWorkingModelResolver(workingModelConfig),
		SourceResolver:       NewSourceResolver(sourceConfig),
	}, nil
}
