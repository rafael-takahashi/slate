import { z } from "zod";

export const patchSlateSchema = z.object({
  content: z.string(),
  version: z.string(),
  isForced: z.boolean(),
});
