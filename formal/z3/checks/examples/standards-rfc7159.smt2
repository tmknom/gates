; expect: sat unsat unsat unsat sat
; trace:examples RFC7159-STRING-COMPARE
; The standard-layer predicate of RFC 7159 on concrete strings. Each check-sat
; asserts the predicate on ground values, so sat means the strings compare
; equal. The expected verdicts come from RFC 7159 §8.3: "Implementations that
; transform the textual representation into sequences of Unicode code units
; and then perform the comparison numerically, code unit by code unit, are
; interoperable". Strings in the model are the sequences after the escaping is
; removed, so the escape spelling in the JSON text does not matter, and no
; Unicode normalization or case folding is part of the comparison.
(push 1) (assert (std-json-string-equal "abc" "abc")) (check-sat) (pop 1) ; => sat: identical
(push 1) (assert (std-json-string-equal "abc" "ABC")) (check-sat) (pop 1) ; => unsat: case differs
(push 1) (assert (std-json-string-equal "abc" "abc ")) (check-sat) (pop 1) ; => unsat: trailing space
(push 1) (assert (std-json-string-equal "\u{e9}" "e\u{301}")) (check-sat) (pop 1) ; => unsat: precomposed and decomposed differ in code units
; §8.3: "a\\b" and "a\u005Cb" in JSON text both denote a, backslash, b.
(push 1) (assert (std-json-string-equal "a\u{5c}b" "a\u{005C}b")) (check-sat) (pop 1) ; => sat: the same character after the escaping is removed
