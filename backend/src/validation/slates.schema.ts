import { z } from "zod";

export const patchSlateSchema = z.object({
  content: z.string(),
  version: z.number(),
  isForced: z.boolean(),
});
