package repositorypolicy

import (
	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/strictyaml"
)

// MaxDocumentBytes は、リポジトリポリシーの大きさの上限である。値の根拠は YAML Formats の「Repository Policy」に記述する。
const MaxDocumentBytes = 64 * 1024

// formatVersion は、受け付ける書式のバージョンである。一つだけを受け付ける理由は YAML Formats の「Repository Policy」に記述する。
const formatVersion = "v1alpha1"

var documentKeys = []string{"version", "policy"}

// parse は、文書から INV-017 を満たす許可 Caller の集合を作る。
// 満たさなかった条件は位置と値を含み得るため捨て、一つの誤りだけを返す。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
func parse(document string) (allowedcaller.ClaimConditionSet, error) {
	if len(document) > MaxDocumentBytes {
		return allowedcaller.ClaimConditionSet{}, errTooLarge
	}
	var c strictyaml.Conditions
	// 読めない文書は Decode が条件を加えるため、下の条件の確認で拒否する
	root, _ := strictyaml.Decode(document, &c)
	fields := strictyaml.ReadFields(root, "", documentKeys, &c)
	if version, ok := strictyaml.ReadString(fields["version"], "version", &c); ok && version != formatVersion {
		c.Add("version is not supported")
	}
	set := allowedcaller.ReadClaimConditionSet(fields["policy"], "policy", &c)
	if len(c.List()) > 0 {
		return allowedcaller.ClaimConditionSet{}, errInvalid
	}
	return set, nil
}
