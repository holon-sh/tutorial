package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/google/jsonschema-go/jsonschema"
	holon "github.com/holon-sh/sdk-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	chat ChatStore
	app  = holon.NewApp(holon.AppConfig{
		Name:        "io.github.holon-sh/tutorial-chat",
		Version:     "1.0.0",
		Description: "Holon tutorial chat app",
		PageDir:     "dist",
	})
)

func readMessages(
	_ context.Context, _ *mcp.ReadResourceRequest,
) (*mcp.ReadResourceResult, error) {
	text, err := json.Marshal(Snapshot{Messages: chat.List()})
	if err != nil {
		return nil, err
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
		URI:      messagesURI,
		MIMEType: "application/json",
		Text:     string(text),
	}}}, nil
}

func notifyMessages(ctx context.Context) {
	app.Server().ResourceUpdated(ctx, &mcp.ResourceUpdatedNotificationParams{URI: messagesURI})
}

func listMessages(_ context.Context, _ struct{}) (Snapshot, error) {
	return Snapshot{Messages: chat.List()}, nil
}

var ListMessages = app.Fn.Read(
	"list_messages",
	"Read the shared conversation and open its interactive view.",
	listMessages,
).Page()

type NewMessage struct {
	Author struct {
		Name string `json:"name"`
	} `json:"author"`
	Text string `json:"text"`
}

// #region send-message-handler

func sendMessage(ctx context.Context, in NewMessage) (Snapshot, error) {
	messages := chat.Send(Author{Name: in.Author.Name}, in.Text)
	notifyMessages(ctx)
	return Snapshot{Messages: messages}, nil
}

// #endregion send-message-handler

var SendMessage = app.Fn.Write(
	"send_message",
	"Send a message to the shared conversation. The author is a display name, not a verified identity.",
	sendMessage,
).NonDestructive()

func main() {
	schema, err := jsonschema.For[Snapshot](nil)
	if err != nil {
		log.Fatal(err)
	}
	// jsonschema-go lets any slice be null, but List never returns nil.
	messages := schema.Properties["messages"]
	messages.Types, messages.Type = nil, "array"
	app.Server().AddResource(&mcp.Resource{
		URI:      messagesURI,
		Name:     "Messages",
		MIMEType: "application/json",
		Meta:     mcp.Meta{"sh.holon/outputSchema": schema},
	}, readMessages)

	if err := app.Serve(context.Background()); err != nil {
		log.Fatal(err)
	}
}
