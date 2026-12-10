import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const PASSWORD = __ENV.PASSWORD || 'password123';
const SEED_FILE = __ENV.SEED_FILE || './seed.json';
const seed = JSON.parse(open(SEED_FILE));
const START_JITTER = Number(__ENV.START_JITTER || 5);

// Per-iteration success: 1 only if the whole student flow finished.
const studentCompleted = new Rate('student_completed');

export const options = {
  scenarios: {
    exam_rush: {
      executor: 'per-vu-iterations',
      vus: Number(__ENV.VUS || 100),
      iterations: 1,
      maxDuration: __ENV.MAX_DURATION || '10m',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    // Request-level failure rate hides per-student failures; this catches them.
    student_completed: ['rate>0.99'],
  },
};

export default function () {
  // Spread arrivals over START_JITTER seconds so we don't instantly open
  // thousands of sockets (macOS listen backlog is small).
  if (START_JITTER > 0) sleep(Math.random() * START_JITTER);
  studentCompleted.add(runStudent());
}

// One simulated student: login -> start -> load questions -> answer each -> submit -> result.
function runStudent() {
  const email = `load-student-${__VU}@load.test`;
  const jsonHeaders = { 'Content-Type': 'application/json' };

  let res = http.post(`${BASE_URL}/login`, JSON.stringify({ email, password: PASSWORD }), {
    headers: jsonHeaders,
    tags: { name: 'POST /login' },
  });
  if (!check(res, { 'login ok': (r) => r.status === 200 })) return false;

  const token = res.json('access_token');
  const auth = { headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' } };

  res = http.post(`${BASE_URL}/exams/${seed.exam_id}/start`, null, {
    ...auth,
    tags: { name: 'POST /exams/:id/start' },
  });
  if (!check(res, { 'start ok': (r) => r.status === 200 || r.status === 201 })) return false;

  const attemptId = res.json('id');

  res = http.get(`${BASE_URL}/attempts/${attemptId}`, {
    ...auth,
    tags: { name: 'GET /attempts/:id' },
  });
  if (!check(res, { 'attempt ok': (r) => r.status === 200 })) return false;

  const questions = res.json('questions') || [];
  let answersOk = true;
  for (const q of questions) {
    if (!q.options || q.options.length === 0) continue;
    const body = JSON.stringify({ selected_option_id: q.options[0].id });
    const r = http.put(`${BASE_URL}/attempts/${attemptId}/answers/${q.id}`, body, {
      ...auth,
      tags: { name: 'PUT /attempts/:id/answers/:questionId' },
    });
    answersOk = check(r, { 'answer ok': (x) => x.status === 201 }) && answersOk;
    sleep(0.05);
  }
  if (!answersOk) return false;

  res = http.post(`${BASE_URL}/attempts/${attemptId}/submit`, null, {
    ...auth,
    tags: { name: 'POST /attempts/:id/submit' },
  });
  if (!check(res, { 'submit ok': (r) => r.status === 204 })) return false;

  res = http.get(`${BASE_URL}/attempts/${attemptId}/result`, {
    ...auth,
    tags: { name: 'GET /attempts/:id/result' },
  });
  return check(res, { 'result ok': (r) => r.status === 200 });
}
