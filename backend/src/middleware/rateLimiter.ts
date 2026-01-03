import { ipKeyGenerator, rateLimit } from 'express-rate-limit'
import { getRequestIpOrThrow } from '../http/request';

export const rateLimiter = rateLimit({
  windowMs: 10 * 1000,
  limit: 10,
  keyGenerator: (req) => {
    const ip = getRequestIpOrThrow(req);
    console.log(`${ipKeyGenerator(ip)}:${req.params.id}`)
    return`${ipKeyGenerator(ip)}:${req.params.id}`;
  },
  handler: (req, res) => {
    res.status(429).json({ error: "rate-limited" });
  },
});
