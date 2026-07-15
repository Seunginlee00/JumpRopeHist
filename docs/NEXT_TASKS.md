# Next Tasks: Student Input Validation and Guardian Relationship

Read this document before continuing student management work.

## Current state

- The student registration modal has a free-text `parent_relationship` field.
- Student and guardian phone fields accept arbitrary text.
- The student number field is parsed as a positive integer on submission, but the input does not yet restrict characters while typing.
- The backend currently stores the relationship as a plain string.

## Next implementation goal

Make student registration safer and faster for instructors by limiting relationship choices and validating number fields consistently in both the React frontend and Go backend.

## 1. Guardian relationship select

Replace the free-text guardian relationship input with a select control.

Initial allowed values:

- `FATHER` — displayed as `부`
- `MOTHER` — displayed as `모`
- `GUARDIAN` — displayed as `보호자`
- `OTHER` — displayed as `기타`

Implementation notes:

- Store the stable English enum value in `student_parents.relationship`.
- Display Korean labels in the UI.
- Validate the value in the Go API; do not trust the frontend select alone.
- Decide whether `OTHER` needs a separate free-text detail field. Do not add it unless it is needed.
- Existing Korean relationship values, if any, need a safe migration or compatibility mapping before validation becomes strict.

## 2. Student number validation

For `student_no`:

- Permit digits only while typing.
- Keep it optional.
- Reject zero, negative values, decimals, spaces, and non-numeric text in the frontend and backend.
- Decide later whether duplicate student numbers are disallowed within the same `class_id`.

## 3. Phone number validation

Apply the same Korean mobile-number rule to both `student_phone` and `parent_phone`.

Suggested input behavior:

- Permit digits only while typing.
- Format the display value as `010-0000-0000` when possible.
- Keep both phone fields optional.
- If a guardian name is entered, require a guardian phone number; if a guardian phone number is entered, require a guardian name.

Suggested backend validation:

```text
^01[016789]-?\d{3,4}-?\d{4}$
```

Normalize a valid phone number before saving it so duplicate checks do not treat `010-1234-5678` and `01012345678` as different values.

## Files likely to change

- `frontend-react/src/App.tsx`
- `frontend-react/src/lib/api.ts`
- `backend-go/student/controller/student.go`
- `backend-go/models/student_parents.go` if an enum/type constraint is added
- `docs/api-contract.md`

## Verification

- Add Go tests for accepted and rejected relationship values.
- Add Go tests for phone and student-number validation.
- Run `go test ./...`.
- Run `npm.cmd run build` in `frontend-react`.
