import express from "express";
import slatesRouter from "./routes/slates";
import { errorHandler } from "./middleware/errorHandler";
import { rateLimiter } from "./middleware/rateLimiter";

const app = express();

app.use(express.json());

app.use(rateLimiter);

app.use("/slates", slatesRouter);

app.use(errorHandler);

export default app;
