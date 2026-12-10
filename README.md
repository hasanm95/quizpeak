# Quizpeak

An online course and exam system. Students watch lessons and sit timed exams. Teachers create content and see results.

This is a proof of work project. The goal is not many features. The goal is to show that the system **survives an exam rush**: thousands of students submit in the same few minutes, and no answer is lost.

Live URL: TODO
Status: TODO (update as you build)

---

## 1. Scope

### In scope
- Students sign up, sign in, and see their courses
- Students watch lessons (text or a video link) and the system remembers where they stopped
- Students start a timed exam, answer questions, and submit
- Students see their score and past attempts
- Teachers create courses, lessons, exams, and questions
- Teachers see how students scored

### Out of scope (do not build)
- Payments
- Video hosting
- Rich text editor
- Email, notifications, certificates
- Anything not needed for the exam rush

If a feature is not on the in scope list, it waits until the load test is done.

---

## 2. Rules that must never break

| # | Rule | How it is protected |
|---|------|---------------------|
| 1 | A student's answers are never lost, even if the internet drops | Each answer is saved to the database as the student picks it. Submit does not carry the answers. It scores what is already saved. |
| 2 | The time limit is respected, even if the student closes the tab and comes back | The server sets `expires_at` when the exam starts. The server clock is the only clock. The browser timer is only for display. |
| 3 | A student cannot submit twice to get a better score | One attempt per student per exam (unique key). Submit is safe to repeat and returns the same result. |
| 4 | Two students never see each other's answers | Every attempt request checks that the attempt belongs to the user in the login token. |

Extra rules:
- Never send `is_correct` to a student.
- Always take `student_id` from the login token. Never from the request body or URL.
- Never trust the `status` column alone for time. Always compare `now()` with `expires_at`.
- The `role` is never taken from a request. Signup always creates a `student`. Teachers are made by hand (see section 5, Roles).

---

## 3. Stack

| Part | Choice |
|------|--------|
| Database | PostgreSQL |
| Backend | golang |
| Hosting | AWS |
| Load test tool | k6 |

---

## 4. Data model

Tables:

- `users` (role is `student` or `teacher`)
- `courses`
- `course_instructors` (which teacher owns which course)
- `course_enrollments` (which student can see which course)
- `modules`
- `lessons`
- `lesson_progress` (where each student stopped)
- `exams`
- `questions`
- `options`
- `exam_attempts`
- `attempt_answers`

### The most important table: `exam_attempts`

| Column | Purpose |
|--------|---------|
| `started_at` | When the student started |
| `expires_at` | The hard deadline. Set by the server at start. |
| `submitted_at` | When the student submitted |
| `status` | `in_progress`, `submitted`, or `expired` |
| `score` | Filled when scored |

Unique key on `(exam_id, student_id)` blocks a second attempt.

### `attempt_answers`

Primary key is `(attempt_id, question_id)`. Saving an answer is an upsert. If the student changes an answer, the same row is updated.

### Data rules the database cannot check (the code must)
- The chosen option must belong to the chosen question.
- The attempt must belong to the logged in student.
- Answers are only accepted before `expires_at`.

### Units
- `lessons.length` is in seconds.
- `lesson_progress.last_seen` is in seconds.
- `exams.time_limit_seconds` is in seconds.
- All times are stored in UTC.

---

## 5. API design

All endpoints except login need a valid token. The user id and role come from the token.

### Auth
| Method | Path | Who | Notes |
|--------|------|-----|-------|
| POST | `/signup` | anyone | Creates a student account. See rules below. |
| POST | `/login` | anyone | Returns a token with `user_id` and `role`. Passwords are stored as hashes. |

### Signup rules
- The request has only `email` and `password`. There is no `name` or `role` field.
- The server always sets `role = 'student'`.
- Email is checked for format and saved in lowercase.
- Password has a minimum length of 8 characters.
- Password is hashed with bcrypt or argon2. The plain password is never saved.
- If the email already exists, return 409. Do not check first and then insert. Insert, and handle the unique key error. This is safe when two requests arrive at the same time.
- After signup: TODO (return a token, or ask the user to log in).
- `/signup` and `/login` have a small rate limit.
- How a new student gets into a course: the teacher who owns the course enrolls them by email via `POST /courses/:id/enrollments`.

### Roles
- Signup can only create students.
- Teachers are made by hand. The person signs up as a normal user, then I run one SQL command to set their `role` to `'teacher'`. I only do this for people I trust.
- There is no teacher signup and no admin endpoint in this project.
- The role is stored in the login token. After a role change, the user must log in again to get a new token.
- Teacher endpoints check `role = 'teacher'` from the token. Enrollment additionally checks that the teacher created the course (`courses.created_by`).

### Student: courses and lessons
| Method | Path | Returns |
|--------|------|---------|
| GET | `/courses` | Courses the student is enrolled in |
| GET | `/courses/:id` | Modules and lessons of the course, with the student's progress |
| PUT | `/lessons/:id/progress` | Saves `last_seen` and `is_completed`. Safe to repeat. |

### Student: exams
| Method | Path | Returns |
|--------|------|---------|
| POST | `/exams/:id/start` | Creates the attempt, or returns the existing one |
| GET | `/attempts/:id` | Questions, options, saved answers, seconds left |
| PUT | `/attempts/:id/answers/:questionId` | Saves one answer |
| POST | `/attempts/:id/submit` | Scores and closes the attempt |
| GET | `/attempts/:id/result` | Score. Only after submit. |
| GET | `/attempts` | The student's past attempts |

### Teacher
| Method | Path | Notes |
|--------|------|-------|
| POST | `/courses` | Creates a course |
| POST | `/courses/:id/enrollments` | Enrolls a student by email. The teacher must own the course. |
| POST | `/courses/:id/modules` | Adds a modules |
| POST | `/modules/:id/lessons` | Adds a lesson |
| POST | `/exams` | Creates an exam with a time limit and `opens_at` |
| POST | `/exams/:id/questions` | Adds a question with its options |
| PATCH | `/exams/:id` | Publish or unpublish |
| GET | `/exams/:id/results` | Scores of students. Only for the teacher who owns the course. |

### Behavior decisions (the exam endpoints)

**POST `/exams/:id/start`**
- Exam must be published and `now() >= opens_at`. Otherwise return an error.
- Student must be enrolled in the course.
- If an attempt already exists, return it. Do not create a new one. Do not reset the timer.
- If not, create it with `expires_at = now() + time_limit_seconds`.
- Safe to call twice.

**GET `/attempts/:id`**
- Attempt must belong to the logged in student.
- Returns seconds left, calculated on the server.
- Never returns `is_correct`.
- If the attempt is past `expires_at` and still `in_progress`, treat it as expired (see submit).

**PUT `/attempts/:id/answers/:questionId`**
- Attempt must belong to the logged in student.
- Attempt must be `in_progress` and `now() < expires_at`.
- Option must belong to the question.
- Upsert the answer.
- Safe to call many times. The last call wins.
- Decision to make: allow a small grace time (for example 5 seconds) for slow networks? TODO decide and write it here.

**POST `/attempts/:id/submit`**
- Attempt must belong to the logged in student.
- If already `submitted`, return the same result. Do not score again.
- If past `expires_at`, still score the saved answers and mark it `expired`. The student does not lose the answers they saved.
- Score is calculated by the server from the saved answers. The request body is ignored.
- Safe to call twice.

**GET `/attempts/:id/result`**
- Only works after submit or expiry.

**Expiry without a submit**
If a student closes the tab and never submits, the attempt stays `in_progress` after `expires_at`. Decision: TODO (options: a background job that scores expired attempts, or score lazily when someone reads it).

### Error responses
TODO: decide the list (401 not logged in, 403 not your attempt, 404 not found, 409 already submitted, 410 or 403 time is over).

---

## 6. Build order

Do these one by one. Do not start the next until the current one works on production.

- [ ] 0. Tiny deploy: `/health` endpoint reads one row from the production database
- [ ] 1. Signup, login, courses, lessons, and progress saving
- [ ] 2. Teacher creates exams and questions
- [ ] 3. Student takes an exam: start, save answers, timer, submit
- [ ] 4. Scoring and results
- [ ] 5. Fake data script (5,000 students, one large exam)
- [ ] 6. Load test, find problems, fix, test again
- [ ] 7. Finish this README

Time box: this should not become a three week build.

---

## 7. Load test plan

### The scenario
One exam opens at a fixed time. Thousands of students log in and take it in the same few minutes.

### What each simulated student does
1. Logs in
2. Opens the exam list and starts the exam
3. Loads the questions
4. Saves answers one by one (with small random pauses)
5. Submits
6. Reads the result

### Setup
- Fake data script creates N students, one course, one exam with about 30 questions. It inserts students directly into the database. Signup is not part of the exam rush, and hashing thousands of passwords would hide the real results.
- Test runs against the real production setup, not my laptop.
- Start small (100 students), then 500, 1,000, 3,000, 5,000.

### Numbers to record each run
- Number of simulated students
- Requests per second
- Response time: median, p95, p99
- Error rate
- Database CPU and connection count
- Server CPU and memory
- **Answers saved vs answers sent** (this must match exactly)

### Target (write before testing)
- p95 response time under: TODO
- Error rate under: TODO
- Lost answers: 0 (not negotiable)

### Things to watch (likely trouble spots)
- Login spike. Password hashing uses a lot of CPU.
- Database connection pool runs out.
- Slow queries when loading questions for everyone at once.
- Many students writing to the same tables at the same time.
- Submit doing slow scoring inside the request.
- Missing indexes.

Do not fix these in advance. Test first, then fix what actually breaks.

### Also test these cases
- The same answer saved twice
- Submit called twice at the same time
- Student closes the tab and comes back
- Answer sent after `expires_at`
- A student calling another student's attempt (must fail)

---

## 8. Results

Fill this in after testing. Be honest. Write what really happened.

### Test 1: first run
- Setup: TODO
- Students: TODO
- Result: TODO

### What broke
TODO

### Why it broke
TODO

### How I fixed it
TODO

### Test 2: after the fix
- Setup: TODO
- Students: TODO
- Result: TODO

(Repeat the sections above for each round.)

### Final numbers

| Metric | Before fixes | After fixes |
|--------|--------------|-------------|
| Students | TODO | TODO |
| Requests per second | TODO | TODO |
| p95 response time | TODO | TODO |
| Error rate | TODO | TODO |
| Lost answers | TODO | TODO |

### What would break next at 10x
TODO (for example: if 50,000 students joined, what fails first and what would I change?)

---

## 9. Definition of done

- [ ] Runs on real production
- [ ] Simulated thousands of students submitting at once
- [ ] Found where it slowed down or lost data
- [ ] Fixed it and tested again
- [ ] Section 8 is complete: what broke, why, how I fixed it, what breaks at 10x
- [ ] All four rules in section 2 are tested

---

## 10. How to run locally

TODO (install, database setup, environment variables, start command)

## 11. How to run the load test

TODO (fake data command, load test command)