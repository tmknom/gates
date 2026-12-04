; expect: sat sat sat unsat unsat unsat sat unsat sat unsat unsat sat sat unsat unsat unsat unsat sat unsat sat sat unsat sat sat sat
; trace:examples RFC7797-B64-FORMAT RFC7797-B64-OPTIONAL RFC7797-CRIT-B64 RFC7797-B64-TRUE-OMIT RFC7797-JWT-B64-FALSE
; Examples of the RFC 7797 predicates on concrete JOSE Headers. Each expected
; verdict follows from the cited sentence of RFC 7797: sat where the header
; satisfies the clause, unsat where it violates it.

(define-fun e7797-base () Header
  (store (store ((as const Header) Absent)
                "alg" (Present (JString "RS256")))
         "kid" (Present (JString "k1"))))
(define-fun e7797-b64 ((v JsonValue)) Header
  (store e7797-base "b64" (Present v)))
(define-fun e7797-crit ((h Header) (names (Seq String))) Header
  (store h "crit" (Present (JStringArray names))))

; RFC7797-B64-FORMAT, §3: "The "b64" value is a JSON boolean, with a default
; value of "true"." The string "false", a number and null are not JSON booleans.
(push 1) (assert (std-b64-format (e7797-b64 (JBoolean true)))) (check-sat) (pop 1) ; true: sat
(push 1) (assert (std-b64-format (e7797-b64 (JBoolean false)))) (check-sat) (pop 1) ; false: sat
(push 1) (assert (std-b64-format e7797-base)) (check-sat) (pop 1) ; no b64: sat
(push 1) (assert (std-b64-format (e7797-b64 (JString "false")))) (check-sat) (pop 1) ; string "false": unsat
(push 1) (assert (std-b64-format (e7797-b64 (JInteger 0)))) (check-sat) (pop 1) ; 0: unsat
(push 1) (assert (std-b64-format (e7797-b64 JNull))) (check-sat) (pop 1) ; null: unsat
; The default value: without b64 the value is true.
(push 1) (assert (b64-value e7797-base)) (check-sat) (pop 1) ; default true: sat
(push 1) (assert (b64-value (e7797-b64 (JBoolean false)))) (check-sat) (pop 1) ; false is not true: unsat

; RFC7797-B64-OPTIONAL, §3: "Use of this Header Parameter is OPTIONAL." The
; predicate is the choice the clause permits, omitting b64: a header without it
; makes that choice, a header with it, of either value, does not.
(push 1) (assert (std-b64-omitted e7797-base)) (check-sat) (pop 1) ; no b64: sat
(push 1) (assert (std-b64-omitted (e7797-b64 (JBoolean true)))) (check-sat) (pop 1) ; b64 true: unsat
(push 1) (assert (std-b64-omitted (e7797-b64 (JBoolean false)))) (check-sat) (pop 1) ; b64 false: unsat

; RFC7797-CRIT-B64, §6: "The "crit" Header Parameter MUST be included with
; "b64" in its set of values when using the "b64" Header Parameter". The
; Condition is using b64, whatever its value. A crit string is not a set of
; values.
(push 1) (assert (std-b64-crit (e7797-crit (e7797-b64 (JBoolean false)) (seq.unit "b64")))) (check-sat) (pop 1) ; b64 false, crit [b64]: sat
(push 1) (assert (std-b64-crit (e7797-crit (store (e7797-b64 (JBoolean false)) "exp" (Present (JInteger 1))) (seq.++ (seq.unit "exp") (seq.unit "b64"))))) (check-sat) (pop 1) ; crit [exp, b64]: sat
(push 1) (assert (std-b64-crit (e7797-b64 (JBoolean false)))) (check-sat) (pop 1) ; b64 false, no crit: unsat
(push 1) (assert (std-b64-crit (e7797-b64 (JBoolean true)))) (check-sat) (pop 1) ; b64 true, no crit: unsat
(push 1) (assert (std-b64-crit (e7797-crit (store (e7797-b64 (JBoolean false)) "exp" (Present (JInteger 1))) (seq.unit "exp")))) (check-sat) (pop 1) ; crit without b64: unsat
(push 1) (assert (std-b64-crit (store (e7797-b64 (JBoolean false)) "crit" (Present (JString "b64"))))) (check-sat) (pop 1) ; crit a string: unsat
(push 1) (assert (std-b64-crit e7797-base)) (check-sat) (pop 1) ; no b64: sat

; RFC7797-B64-TRUE-OMIT, §7: "While it is legal to use "b64" with a "true"
; value, it is RECOMMENDED that "b64" simply be omitted in this case".
(push 1) (assert (std-b64-true-omit (e7797-crit (e7797-b64 (JBoolean true)) (seq.unit "b64")))) (check-sat) (pop 1) ; b64 true: unsat
(push 1) (assert (std-b64-true-omit (e7797-crit (e7797-b64 (JBoolean false)) (seq.unit "b64")))) (check-sat) (pop 1) ; b64 false: sat
(push 1) (assert (std-b64-true-omit e7797-base)) (check-sat) (pop 1) ; no b64: sat

; RFC7797-JWT-B64-FALSE, §7: "JSON Web Tokens [JWT] MUST NOT use "b64" with a
; "false" value." The string "false" is not the JSON value false; its format is
; RFC7797-B64-FORMAT's.
(push 1) (assert (std-jwt-b64-not-false (e7797-crit (e7797-b64 (JBoolean false)) (seq.unit "b64")))) (check-sat) (pop 1) ; b64 false: unsat
(push 1) (assert (std-jwt-b64-not-false (e7797-crit (e7797-b64 (JBoolean true)) (seq.unit "b64")))) (check-sat) (pop 1) ; b64 true: sat
(push 1) (assert (std-jwt-b64-not-false e7797-base)) (check-sat) (pop 1) ; no b64: sat
(push 1) (assert (std-jwt-b64-not-false (e7797-b64 (JString "false")))) (check-sat) (pop 1) ; string "false": sat
