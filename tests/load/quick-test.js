import http from "k6/http";
import { check } from "k6";

export const options = {
  vus: 1,
  duration: "10s",
};

export default function() {
  // Test health endpoint
  let response = http.get("http://localhost:8080/health");
  check(response, {
    "health check status 200": (r) => r.status === 200,
    "health check has ok status": (r) => r.json().status === "ok",
  });

  // Test product endpoint
  response = http.get("http://localhost:8080/api/v1/products");
  check(response, {
    "products endpoint status 200": (r) => r.status === 200,
    "products endpoint returns data": (r) => r.json().data \!== undefined,
  });

  // Test registration with unique email
  const userData = {
    email: `loadtest_${Date.now()}@test.com`,
    password: "TestPass123\!",
    first_name: "Load",
    last_name: "Test",
    phone: "+1234567890"
  };

  response = http.post(
    "http://localhost:8080/api/v1/auth/register",
    JSON.stringify(userData),
    { headers: { "Content-Type": "application/json" } }
  );
  
  check(response, {
    "registration status 201": (r) => r.status === 201,
  });
}
