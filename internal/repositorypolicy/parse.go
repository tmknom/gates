package repositorypolicy

import (
	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/policydocument"
	"github.com/tmknom/gates/internal/strictyaml"
)

// MaxDocumentBytes は、リポジトリポリシーの大きさの上限である。値の根拠は YAML Formats の「Repository Policy」に記述する。
const MaxDocumentBytes = 64 * 1024

// formatVersion は、受け付ける書式のバージョンである。一つだけを受け付ける理由は YAML Formats の「Repository Policy」に記述する。
const formatVersion = "v1alpha1"

var documentKeys = []string{"version", "policy"}

// parse は、文書から INV-017 を満たす許可 Caller の集合を作り、作れなければ拒否の理由を、rejected を true にして返す。
// 満たさなかった条件は位置と値を含み得るため捨て、一つの理由だけを返す。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
func parse(document string) (set allowedcaller.Set, reason failure.Reason, rejected bool) {
	if len(document) > MaxDocumentBytes {
		return allowedcaller.Set{}, failure.NewReason(conditionTooLarge), true
	}
	var c strictyaml.Conditions
	// 読めない文書は Decode が条件を加えるため、下の条件の確認で拒否する
	root, _ := strictyaml.Decode(document, &c)
	fields := strictyaml.ReadFields(root, "", documentKeys, &c)
	if version, ok := strictyaml.ReadString(fields["version"], "version", &c); ok && version != formatVersion {
		c.Add("version is not supported")
	}
	set = policydocument.ReadAllowedCallers(fields["policy"], "policy", &c)
	if len(c.List()) > 0 {
		return allowedcaller.Set{}, failure.NewReason(conditionInvalid), true
	}
	return set, failure.Reason{}, false
}
