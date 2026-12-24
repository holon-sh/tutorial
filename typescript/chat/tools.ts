import { z } from "zod";

const viewerSchema = z.object({
  name: z.string().optional(),
  issuer: z.string(),
  subject: z.string(),
});

const messageSchema = z.object({
  id: z.string(),
  author: viewerSchema.partial(),
  text: z.string(),
});
export type Message = z.infer<typeof messageSchema>;
const snapshotSchema = z.object({
  messages: z.array(messageSchema),
  viewer: viewerSchema.optional(),
});
export type Snapshot = z.infer<typeof snapshotSchema>;

export const messagesUri = "chat://messages";
export const messagesResource = {
  mimeType: "application/json",
  _meta: { "sh.holon/outputSchema": z.toJSONSchema(snapshotSchema) },
};
