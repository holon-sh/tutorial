from pathlib import Path

from holon.app import App
from mcp.server.mcpserver import Context
from pydantic import TypeAdapter

from store import ChatStore
from tools import AuthorName, Snapshot, messages_uri

chat = ChatStore()
app = App(
    "io.github.holon-sh/tutorial-chat",
    version="1.0.0",
    description="Holon tutorial chat app",
    page=Path(__file__).parent / "dist",
)


@app.fn.read(page=True)
def list_messages() -> Snapshot:
    """Read the shared conversation and open its interactive view."""
    return {"messages": chat.messages}


# region send-message-handler
@app.fn.write(destructive=False)
async def send_message(author: AuthorName, text: str, ctx: Context) -> Snapshot:
    """Send a message to the shared conversation.

    The author is a display name, not a verified identity.
    """
    messages = chat.send({"author": {"name": author.name}, "text": text})
    await ctx.notify_resource_updated(messages_uri)
    return {"messages": messages}


# endregion send-message-handler


@app.server.resource(
    messages_uri,
    name="Messages",
    mime_type="application/json",
    meta={"sh.holon/outputSchema": TypeAdapter(Snapshot).json_schema()},
)
def read_messages() -> Snapshot:
    return {"messages": chat.messages}
