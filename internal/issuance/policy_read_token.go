package issuance

// PolicyReadToken は、発行結果と照合済みのポリシー読み取りトークンが運ぶポリシー読み取りトークンである。
// 型は GitHub Client に置き、値を取り出すメソッドを非公開にする。値を取り出せるのが GitHub Client だけであることを、静的な検査でなく型で守るため。
// この package は値を読まず、印のメソッドで、ほかの資格情報の型を取り違えて運ばないようにする。
type PolicyReadToken interface {
	MarkPolicyReadToken()
}
