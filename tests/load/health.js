import { check, sleep } from "k6";
import http from "k6/http";

const origin = (
  __ENV.OPEN_TAG_SMOKE_API_URL || "http://127.0.0.1:8080"
).replace(/\/$/, "");

export const options = {
  vus: 5,
  duration: "10s",
  thresholds: {
    checks: ["rate==1"],
    http_req_failed: ["rate==0"],
    http_req_duration: ["p(95)<500"],
  },
};

export default function healthSmoke() {
  const response = http.get(`${origin}/health/ready`, {
    tags: { name: "management_readiness" },
    timeout: "3s",
  });
  check(response, {
    "readiness returns 200": ({ status }) => status === 200,
    "management API is healthy": (result) =>
      result.status === 200 && result.json("status") === "healthy",
  });
  sleep(0.1);
}
