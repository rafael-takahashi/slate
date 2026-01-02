import "dotenv/config";
import app from "./app";
import { env } from "./config/env";
import { checkDbConnection } from "./db";

const startServer = async () => {
  try {
    await checkDbConnection();
    app.listen(env.port, () => {
      console.log(`Server running on port ${env.port}`);
    });
  } catch (err) {
    console.error("Failed to connect to database", err);
    process.exit(1);
  }
};

startServer();
