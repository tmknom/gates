package issuance

// AppJWT は、発行を進める部品が運ぶ GitHub App JWT である。
// 型は GitHub Client に置き、値を取り出すメソッドを非公開にする。値を取り出せるのが GitHub Client だけであることを、静的な検査でなく型で守るため。
// 運ぶ側は値を読まず、印のメソッドで、ほかの資格情報の型を取り違えて運ばないようにする。
type AppJWT interface {
	MarkAppJWT()
}
