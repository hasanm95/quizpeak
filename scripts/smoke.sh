#!/usr/bin/env bash
set -euo pipefail

# End-to-end smoke test for the quizpeak API.
# Requires: the API running, the compose `db` container running (used only to
# promote the teacher role, since there is no endpoint for that yet), curl, jq.
# Usage: BASE_URL=http://localhost:8080 ./scripts/smoke.sh

BASE_URL="${BASE_URL:-http://localhost:8080}"

cd "$(dirname "$0")/.."
if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi
DB_USER="${DB_USER:-postgres}"
DB_NAME="${DB_NAME:-quizpeak_db}"

for bin in curl jq docker; do
  command -v "$bin" >/dev/null 2>&1 || { echo "missing dependency: $bin" >&2; exit 1; }
done

tmp="$(mktemp -d)"
teacher_id=""
student_id=""
course_id=""

psql_db() {
  docker compose exec -T db psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 "$@" >/dev/null
}

cleanup() {
  if [[ -n "$course_id" ]]; then
    psql_db -c "DELETE FROM courses WHERE id=$course_id;" || true
  fi
  if [[ -n "$teacher_id" || -n "$student_id" ]]; then
    psql_db -c "DELETE FROM users WHERE id IN (${teacher_id:-0}, ${student_id:-0});" || true
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT

# call METHOD PATH [TOKEN] [JSON]
call() {
  local method="$1" path="$2" token="${3:-}" data="${4:-}"
  local -a args=(-sS -o "$tmp/body" -w '%{http_code}' -X "$method" "$BASE_URL$path")
  if [[ -n "$token" ]]; then args+=(-H "Authorization: Bearer $token"); fi
  if [[ -n "$data" ]]; then args+=(-H 'Content-Type: application/json' -d "$data"); fi
  curl "${args[@]}"
}

expect() {
  local want="$1" got="$2" what="$3"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL  $what: expected HTTP $want, got $got" >&2
    echo "body: $(cat "$tmp/body" 2>/dev/null || true)" >&2
    exit 1
  fi
  echo "ok    $what ($got)"
}

json() { jq -r "$1" "$tmp/body"; }

echo "== waiting for $BASE_URL/health =="
code=""
for _ in $(seq 1 30); do
  code="$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/health" || true)"
  [[ "$code" == "200" ]] && break
  sleep 1
done
[[ "$code" == "200" ]] || { echo "server not ready at $BASE_URL" >&2; exit 1; }
echo "ok    health (200)"

suffix="$(date +%s)-$$"
teacher_email="teacher-$suffix@test.dev"
student_email="student-$suffix@test.dev"
password="password123"

echo "== auth =="
teacher_signup="$(jq -nc --arg e "$teacher_email" --arg p "$password" '{email:$e,password:$p}')"
expect 201 "$(call POST /signup "" "$teacher_signup")" "signup teacher"
teacher_id="$(json '.id')"
psql_db -c "UPDATE users SET role='teacher' WHERE id=$teacher_id;"

teacher_login="$(jq -nc --arg e "$teacher_email" --arg p "$password" '{email:$e,password:$p}')"
expect 200 "$(call POST /login "" "$teacher_login")" "login teacher"
teacher_token="$(json '.access_token')"

student_signup="$(jq -nc --arg e "$student_email" --arg p "$password" '{email:$e,password:$p}')"
expect 201 "$(call POST /signup "" "$student_signup")" "signup student"
student_id="$(json '.id')"

student_login="$(jq -nc --arg e "$student_email" --arg p "$password" '{email:$e,password:$p}')"
expect 200 "$(call POST /login "" "$student_login")" "login student"
student_token="$(json '.access_token')"

echo "== teacher creates content =="
course_payload="$(jq -nc --arg t "Smoke Course" '{title:$t}')"
expect 201 "$(call POST /courses "$teacher_token" "$course_payload")" "create course"
course_id="$(json '.id')"

module_payload="$(jq -nc --arg t "Module 1" --argjson s 1 '{title:$t,sort_order:$s}')"
expect 201 "$(call POST "/courses/$course_id/modules" "$teacher_token" "$module_payload")" "create module"
module_id="$(json '.id')"

lesson_payload="$(jq -nc --arg t "Lesson 1" --argjson n 600 --arg v "https://example.com/v.mp4" --arg c "intro" --argjson s 1 '{title:$t,length:$n,video_url:$v,content:$c,sort_order:$s}')"
expect 201 "$(call POST "/modules/$module_id/lessons" "$teacher_token" "$lesson_payload")" "create lesson"

opens_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
exam_payload="$(jq -nc --arg t "Smoke Exam" --arg d "smoke" --argjson l 600 --arg o "$opens_at" --argjson pub true --argjson cid "$course_id" '{title:$t,description:$d,time_limit_seconds:$l,opens_at:$o,is_published:$pub,course_id:$cid}')"
expect 201 "$(call POST /exams "$teacher_token" "$exam_payload")" "create exam"
exam_id="$(json '.id')"

question_payload="$(jq -nc --arg t "2+2?" --argjson p 5 --argjson s 1 '{title:$t,points:$p,sort_order:$s}')"
expect 201 "$(call POST "/exams/$exam_id/questions" "$teacher_token" "$question_payload")" "add question"
question_id="$(json '.id')"

option_correct="$(jq -nc --arg t "4" --argjson c true '{option_text:$t,is_correct:$c}')"
expect 201 "$(call POST "/questions/$question_id/options" "$teacher_token" "$option_correct")" "add correct option"
correct_option_id="$(json '.id')"

option_wrong="$(jq -nc --arg t "5" --argjson c false '{option_text:$t,is_correct:$c}')"
expect 201 "$(call POST "/questions/$question_id/options" "$teacher_token" "$option_wrong")" "add wrong option"

echo "== teacher enrolls the student =="
enroll_payload="$(jq -nc --arg e "$student_email" '{email:$e}')"
expect 201 "$(call POST "/courses/$course_id/enrollments" "$teacher_token" "$enroll_payload")" "enroll student"
expect 403 "$(call POST "/courses/$course_id/enrollments" "$student_token" "$enroll_payload")" "student cannot enroll (teacher-only route)"

echo "== student takes exam =="
expect 201 "$(call POST "/exams/$exam_id/start" "$student_token")" "start exam"
attempt_id="$(json '.id')"

answer_payload="$(jq -nc --argjson o "$correct_option_id" '{selected_option_id:$o}')"
expect 201 "$(call PUT "/attempts/$attempt_id/answers/$question_id" "$student_token" "$answer_payload")" "save answer"

echo "== submission flow =="
expect 204 "$(call POST "/attempts/$attempt_id/submit" "$student_token")" "submit attempt"
expect 204 "$(call POST "/attempts/$attempt_id/submit" "$student_token")" "repeat submit is idempotent (204)"
expect 404 "$(call POST /attempts/999999999/submit "$student_token")" "submit unknown attempt (404)"

expect 200 "$(call GET "/attempts/$attempt_id/result" "$student_token")" "get result"
score="$(json '.score')"
[[ "$score" == "5" ]] || { echo "FAIL  expected score 5, got $score" >&2; exit 1; }
echo "ok    score = $score"

echo "== teacher views results =="
expect 200 "$(call GET "/exams/$exam_id/results" "$teacher_token")" "teacher views exam results"
expect 403 "$(call GET "/exams/$exam_id/results" "$student_token")" "student cannot view results (teacher-only)"

echo "ALL SMOKE CHECKS PASSED"
