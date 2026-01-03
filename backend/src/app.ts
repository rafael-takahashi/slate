import express, { Request, Response, NextFunction } from "express";
import slatesRouter from "./routes/slates";
import { errorHandler } from "./middleware/errorHandler";

const app = express();

app.use(express.json());

app.use("/slates", slatesRouter);

app.use(errorHandler);

export default app;
