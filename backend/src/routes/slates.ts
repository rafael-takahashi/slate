import { Router } from "express";
import {
  getSlate,
  createSlate,
  updateSlate,
} from "../services/slates.service";

const slatesRouter = Router();

slatesRouter.get("/:id", async (req, res, next) => {
  try {
    const result = await getSlate(req.params.id);

    if (!result.ok) {
      return res.status(404).json({ error: "not-found" });
    }

    return res.json(result.slate);
  } catch (err) {
    next(err);
  }
});

slatesRouter.post("/:id", async (req, res, next) => {
  try {
    const result = await createSlate(req.params.id);

    if (!result.ok && result.alreadyExists) {
      return res.status(409).json({ error: "already-exists" });
    }

    return res.status(201).json(result.slate);
  } catch (err) {
    next(err);
  }
});

slatesRouter.patch("/:id", async (req, res, next) => {
  try {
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

    if (!result.ok) {
      if (result.notFound) {
        return res.status(404).json({ error: "not-found" });
      }
      if (result.conflict) {
        return res.status(409).json({ error: "conflict" });
      }
    }

    return res.json({ version: result.version });
  } catch (err) {
    next(err);
  }
});

export default slatesRouter;
