import { Request } from "express";

export const getRequestIpOrThrow = (req: Request): string => {
  if (!req.ip) {
    throw new Error("request IP is missing");
  }
  return req.ip;
};
