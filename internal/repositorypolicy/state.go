package repositorypolicy

// State は、対象 1 件のリポジトリポリシーの状態で、発行許可の確定がリポジトリポリシーの条件を判定する入力である。
// 有効なリポジトリポリシーか、有効なリポジトリポリシーがない理由（ファイルがない、ファイルでない、大きすぎる、不正）のどれかである。
// ゼロ値は状態ではなく、Authorize は初期化の漏れとして拒否する。
type State struct {
	kind   stateKind
	policy Policy
}

type stateKind int

const (
	stateUninitialized stateKind = iota
	stateValid
	stateNotFound
	stateNotFile
	stateTooLarge
	stateInvalid
)

// ValidPolicy は、有効なリポジトリポリシーがある状態である。
func ValidPolicy(policy Policy) State {
	return State{kind: stateValid, policy: policy}
}

// PolicyNotFound は、リポジトリポリシーのパスにファイルがない状態である。
func PolicyNotFound() State {
	return State{kind: stateNotFound}
}

// PolicyNotFile は、リポジトリポリシーのパスにあるのがファイルでない状態である。
func PolicyNotFile() State {
	return State{kind: stateNotFile}
}

// PolicyTooLarge は、リポジトリポリシーが大きさの上限を超える状態である。
func PolicyTooLarge() State {
	return State{kind: stateTooLarge}
}

// PolicyInvalid は、取得した文書の書式か内容が不正で、リポジトリポリシーを作れなかった状態である。
func PolicyInvalid() State {
	return State{kind: stateInvalid}
}

// IsZero は、構築関数と取得の結果の翻訳を経ていないゼロ値かを返す。
func (s State) IsZero() bool {
	return s.kind == stateUninitialized
}
