import { randomUUID } from "node:crypto";
import { FnError } from "holon-sh";
import type { Message } from "./tools.ts";

export class ChatStore {
  private readonly messages: Message[] = [];

  list() {
    return this.messages;
  }

  //#region send-message
  send(input: Omit<Message, "id">): Message[] {
    throw new FnError("Implement send in the Build an app tutorial.");
  }
  //#endregion send-message
}
