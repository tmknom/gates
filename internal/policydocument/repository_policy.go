package policydocument

import (
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/strictyaml"
)

// repositoryPolicyFormatVersion は、受け付ける書式のバージョンである。一つだけを受け付ける理由は YAML Formats の「Repository Policy」に記述する。
const repositoryPolicyFormatVersion = "v1alpha1"

var repositoryPolicyDocumentKeys = []string{"version", "policy"}

// ReadRepositoryPolicy は、対象 1 件のリポジトリポリシーの取得の結果を、リポジトリポリシーの状態に翻訳する。取得した文書はここで読む。
func ReadRepositoryPolicy(result repositorypolicy.FetchResult) repositorypolicy.State {
	return result.Read(readRepositoryPolicy)
}

// readRepositoryPolicy は、文書から INV-017 を満たすリポジトリポリシーを作り、作れなければ有効なリポジトリポリシーがない状態を返す。
// 一部でも満たさなければ文書の全体を不正とし、満たす許可 Caller だけでリポジトリポリシーを作らない（RULE-016）。
// 満たさなかった条件は位置と値を含み得るため捨てる。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
func readRepositoryPolicy(document string) repositorypolicy.State {
	if len(document) > repositorypolicy.MaxDocumentBytes {
		return repositorypolicy.PolicyTooLarge()
	}
	var c strictyaml.Conditions
	// 読めない文書は Decode が条件を加えるため、下の条件の確認で拒否する
	root, _ := strictyaml.Decode(document, &c)
	fields := strictyaml.ReadFields(root, "", repositoryPolicyDocumentKeys, &c)
	if version, ok := strictyaml.ReadString(fields["version"], "version", &c); ok && version != repositoryPolicyFormatVersion {
		c.Add("version is not supported")
	}
	allowedCallers := ReadAllowedCallers(fields["policy"], "policy", &c)
	if len(c.List()) > 0 {
		return repositorypolicy.PolicyInvalid()
	}
	return repositorypolicy.ValidPolicy(repositorypolicy.New(allowedCallers))
}
