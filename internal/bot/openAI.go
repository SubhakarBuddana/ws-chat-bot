package bot

import (
	"context"
	"errors"
	"os"
	"time"

	openai "github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
	"github.com/openai/openai-go/v2/shared"
)

type OpenAIReplier struct {
	client openai.Client // NOTE: value, not *openai.Client
	model  string
}

type OpenAIOpts struct {
	APIKey string
	Model  string // e.g. "gpt-4.1-mini" or "gpt-4o"
}

func NewOpenAIReplier(opts OpenAIOpts) (*OpenAIReplier, error) {
	apiKey := opts.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		return nil, errors.New("OPENAI_API_KEY not set")
	}
	model := opts.Model
	if model == "" {
		model = "gpt-4.1-mini"
	}
	client := openai.NewClient(option.WithAPIKey(apiKey)) // returns value, not pointer
	return &OpenAIReplier{client: client, model: model}, nil
}

func (r *OpenAIReplier) GetReply(userText string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := r.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage("You are a concise, friendly chat assistant."),
			openai.UserMessage(userText),
		},
		Model: shared.ChatModel(r.model), // cast string to the expected type
	})
	if err != nil || len(resp.Choices) == 0 {
		return "Sorry, I had trouble reaching the AI service. Please try again."
	}
	return resp.Choices[0].Message.Content
}
