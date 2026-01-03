import { Router } from "express";
import { updateSlate } from "../services/slates.service";

const router = Router();

router.patch("/:id", async (req, res) => {
  const { content, version, isForced } = req.body;

  if (typeof content !== "string" || typeof version !== "number") {
    return res.status(400).json({ error: "invalid-payload" });
  }

  const result = await updateSlate({
    id: req.params.id,
    content,
    version,
    isForced,
  });

  if (!result.ok && result.conflict) {
    return res.status(409).json({
      error: "version-mismatch",
    });
  }

  res.json({
    version: result.version,
  });
});

export default router;
