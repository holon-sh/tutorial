from typing import NotRequired, TypedDict

from pydantic import BaseModel


class Author(TypedDict):
    name: NotRequired[str]
    issuer: NotRequired[str]
    subject: NotRequired[str]


class Viewer(TypedDict):
    name: NotRequired[str]
    issuer: str
    subject: str


class NewMessage(TypedDict):
    author: Author
    text: str


class Message(NewMessage):
    id: str


class Snapshot(TypedDict):
    messages: list[Message]
    viewer: NotRequired[Viewer]


class AuthorName(BaseModel, extra="forbid"):
    name: str


messages_uri = "chat://messages"
