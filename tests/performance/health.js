import http from "k6/http";
import { check } from "k6";

export const options = {
  vus: 1,
  iterations: 5,
  thresholds: {
    http_req_failed: ["rate<0.01"],
    checks: ["rate==1"],
    http_req_duration: ["p(95)<500"]
  }
};

export default function () {
  const response = http.get("http://127.0.0.1:8080/api/v1/health");

  check(response, {
    "health endpoint returns 200": (r) => r.status === 200
  });
}
