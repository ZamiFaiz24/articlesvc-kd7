import http from 'k6/http';
import { check } from 'k6';

export const options = {
  scenarios: {
    article_list: {
      executor: 'constant-vus',
      vus: 50,
      duration: '60s',
    },
  },
};

const BASE_URL = 'http://localhost:8080';

export default function () {
  const response = http.get(`${BASE_URL}/articles`);

  check(response, {
    'status is 200': (r) => r.status === 200,
    'response contains data': (r) => {
      try {
        return Array.isArray(r.json('data'));
      } catch {
        return false;
      }
    },
  });
}
