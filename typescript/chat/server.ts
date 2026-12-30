import { App } from "holon-sh";
import { ChatStore } from "./store.ts";
import { messagesResource, messagesUri, type Snapshot } from "./tools.ts";

const chat = new ChatStore();
const app = new App({
  name: "io.github.holon-sh/tutorial-chat",
  version: "1.0.0",
  description: "Holon tutorial chat app",
  page: new URL("./dist/", import.meta.url),
  capabilities: { resources: { subscribe: true } },
  handler: { legacy: "reject" },
  setup: (server) => {
    server.registerResource("Messages", messagesUri, messagesResource, () => ({
      contents: [
        {
          uri: messagesUri,
          mimeType: "application/json",
          text: JSON.stringify({ messages: chat.list() }),
        },
      ],
    }));
  },
});
export default app;

/** Read the shared conversation and open its interactive view. */
export const list_messages = app.fn.read(
  (): Snapshot => ({ messages: chat.list() }),
  { page: true },
);

//#region send-message-handler
/** Send a message to the shared conversation. The author is a display name, not a verified identity. */
export const send_message = app.fn.write(
  (input: { author: { name: string }; text: string }): Snapshot => {
    const messages = chat.send(input);
    app.notify.resourceUpdated(messagesUri);
    return { messages };
  },
  { destructive: false },
);
//#endregion send-message-handler
