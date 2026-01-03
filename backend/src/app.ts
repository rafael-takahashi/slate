import express from "express";
import slatesRouter from "./routes/slates";

const app = express();

app.use(express.json());

app.get("/health", (_req, res) => {
  res.json({ status: "ok" });
});

app.use("/slates", slatesRouter);

export default app;
