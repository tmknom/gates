; expect: sat unsat unsat unsat unsat unsat unsat
; trace:checks GOJ-ISS
; Verification Cases of iss: the model accepts only the fixed Issuer, compared exactly.
(push 1) (assert (accepts-with "iss" (Present (JString "https://token.actions.githubusercontent.com")))) (check-sat) (pop 1) ; fixed Issuer: sat
(push 1) (assert (accepts-with "iss" (Present (JString "https://token.actions.githubusercontent.com/")))) (check-sat) (pop 1) ; trailing slash: unsat
(push 1) (assert (accepts-with "iss" (Present (JString "https://TOKEN.actions.githubusercontent.com")))) (check-sat) (pop 1) ; different case: unsat
(push 1) (assert (accepts-with "iss" (Present (JString "https://token.actions.githubusercontent.com/octo-org")))) (check-sat) (pop 1) ; another Issuer with a path: unsat
(push 1) (assert (accepts-with "iss" (Present (JStringArray (seq.unit "https://token.actions.githubusercontent.com"))))) (check-sat) (pop 1) ; array: unsat
(push 1) (assert (accepts-with "iss" (Present (JInteger 1)))) (check-sat) (pop 1) ; JSON number: unsat
(push 1) (assert (accepts-with "iss" Absent)) (check-sat) (pop 1) ; missing: unsat
