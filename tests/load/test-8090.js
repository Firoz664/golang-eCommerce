import http from "k6/http";
import { check } from "k6";

export const options = {
  vus: 2,
  duration: "30s",
};

export default function() {
  const response = http.get("http://localhost:8090/health");
  check(response, {
    "status is 200": (r) => r.status === 200,
    "response has status": (r) => r.json().status === "healthy",
  });
}
