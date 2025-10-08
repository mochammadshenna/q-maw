package flows

import (
	"context"
	"fmt"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// WorkflowFlowManager manages development workflow flows
type WorkflowFlowManager struct {
	genkit *genkit.Genkit
}

// NewWorkflowFlowManager creates a new workflow flow manager
func NewWorkflowFlowManager(g *genkit.Genkit) *WorkflowFlowManager {
	return &WorkflowFlowManager{genkit: g}
}

// SetupWorkflowFlows sets up all workflow-related flows
func (wfm *WorkflowFlowManager) SetupWorkflowFlows() {
	// Vue project standards flow
	genkit.DefineFlow(wfm.genkit, "vue-project-standards", func(ctx context.Context, input *VueProjectStandardsInput) (*VueProjectStandardsOutput, error) {
		prompt := genkit.LookupPrompt(wfm.genkit, "vue-project-standards")
		if prompt == nil {
			return nil, fmt.Errorf("vue-project-standards prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result VueProjectStandardsOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Project structure generator flow
	genkit.DefineFlow(wfm.genkit, "project-structure-generator", func(ctx context.Context, input *ProjectStructureInput) (*ProjectStructureOutput, error) {
		prompt := genkit.LookupPrompt(wfm.genkit, "project-structure-generator")
		if prompt == nil {
			return nil, fmt.Errorf("project-structure-generator prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result ProjectStructureOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Development workflow flow
	genkit.DefineFlow(wfm.genkit, "development-workflow", func(ctx context.Context, input *DevelopmentWorkflowInput) (*DevelopmentWorkflowOutput, error) {
		prompt := genkit.LookupPrompt(wfm.genkit, "development-workflow")
		if prompt == nil {
			return nil, fmt.Errorf("development-workflow prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result DevelopmentWorkflowOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// New command generator flow
	genkit.DefineFlow(wfm.genkit, "new-command-generator", func(ctx context.Context, input *NewCommandInput) (string, error) {
		prompt := genkit.LookupPrompt(wfm.genkit, "new-command-generator")
		if prompt == nil {
			return "", fmt.Errorf("new-command-generator prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return "", err
		}

		return resp.Text(), nil
	})

	// Image optimization flow
	genkit.DefineFlow(wfm.genkit, "image-optimization", func(ctx context.Context, input *ImageOptimizationInput) (*ImageOptimizationOutput, error) {
		prompt := genkit.LookupPrompt(wfm.genkit, "image-optimization")
		if prompt == nil {
			return nil, fmt.Errorf("image-optimization prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result ImageOptimizationOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Code review flow
	genkit.DefineFlow(wfm.genkit, "code-review", func(ctx context.Context, input *CodeReviewInput) (*CodeReviewOutput, error) {
		prompt := genkit.LookupPrompt(wfm.genkit, "code-review")
		if prompt == nil {
			return nil, fmt.Errorf("code-review prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result CodeReviewOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Testing standards flow
	genkit.DefineFlow(wfm.genkit, "testing-standards", func(ctx context.Context, input *TestingStandardsInput) (*TestingStandardsOutput, error) {
		prompt := genkit.LookupPrompt(wfm.genkit, "testing-standards")
		if prompt == nil {
			return nil, fmt.Errorf("testing-standards prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result TestingStandardsOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})
}

// Input/Output types for workflow flows

type VueProjectStandardsInput struct {
	ProjectType string `json:"projectType"`
	Task        string `json:"task"`
	Code        string `json:"code"`
}

type VueProjectStandardsOutput struct {
	Compliance  bool   `json:"compliance"`
	Issues      string `json:"issues"`
	Suggestions string `json:"suggestions"`
	Standards   string `json:"standards"`
}

type ProjectStructureInput struct {
	ProjectType  string `json:"projectType"`
	Features     string `json:"features"`
	Requirements string `json:"requirements"`
}

type ProjectStructureOutput struct {
	Structure     string `json:"structure"`
	Files         string `json:"files"`
	Commands      string `json:"commands"`
	Documentation string `json:"documentation"`
}

type DevelopmentWorkflowInput struct {
	Task        string `json:"task"`
	ProjectType string `json:"projectType"`
	CurrentStep string `json:"currentStep"`
}

type DevelopmentWorkflowOutput struct {
	NextSteps string `json:"nextSteps"`
	Checklist string `json:"checklist"`
	Commands  string `json:"commands"`
	Testing   string `json:"testing"`
}

type NewCommandInput struct {
	CommandName string `json:"commandName"`
	Description string `json:"description"`
	Steps       string `json:"steps"`
	Examples    string `json:"examples"`
}

type ImageOptimizationInput struct {
	ImagePaths string `json:"imagePaths"`
	Quality    int    `json:"quality"`
	Formats    string `json:"formats"`
}

type ImageOptimizationOutput struct {
	Commands        string `json:"commands"`
	Steps           string `json:"steps"`
	ExpectedOutputs string `json:"expectedOutputs"`
	Optimization    string `json:"optimization"`
}

type CodeReviewInput struct {
	Code      string `json:"code"`
	Language  string `json:"language"`
	Framework string `json:"framework"`
	Standards string `json:"standards"`
}

type CodeReviewOutput struct {
	Score        int    `json:"score"`
	Issues       string `json:"issues"`
	Suggestions  string `json:"suggestions"`
	Compliance   string `json:"compliance"`
	Improvements string `json:"improvements"`
}

type TestingStandardsInput struct {
	Component string `json:"component"`
	TestType  string `json:"testType"`
	Framework string `json:"framework"`
}

type TestingStandardsOutput struct {
	TestPlan  string `json:"testPlan"`
	TestCases string `json:"testCases"`
	Commands  string `json:"commands"`
	Coverage  string `json:"coverage"`
}
