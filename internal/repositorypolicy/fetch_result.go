package repositorypolicy

// MaxDocumentBytes は、リポジトリポリシーの大きさの上限である。値の根拠は YAML Formats の「Repository Policy」に記述する。
const MaxDocumentBytes = 64 * 1024

// FetchResult は、対象 1 件のリポジトリポリシーの取得の結果である。
// 取得できなかったことを表す値は作れず、取得できない対象を判定に渡せない。
// ゼロ値は取得の結果ではなく、Read はゼロ値の状態に翻訳する。
type FetchResult struct {
	kind     fetchKind
	document string
}

type fetchKind int

const (
	uninitialized fetchKind = iota
	fetchedDocument
	notFound
	notFile
	tooLarge
)

// Document は、文書を取得できた結果である。文書は読み取る前の文字列で、大きさと内容は Read に渡す読み方が確かめる。
func Document(document string) FetchResult {
	return FetchResult{kind: fetchedDocument, document: document}
}

// NotFound は、リポジトリポリシーのパスにファイルがない結果である。
func NotFound() FetchResult {
	return FetchResult{kind: notFound}
}

// NotFile は、リポジトリポリシーのパスにあるのがファイルでない結果である。
func NotFile() FetchResult {
	return FetchResult{kind: notFile}
}

// TooLarge は、ファイルが大きさの上限を超える結果である。
func TooLarge() FetchResult {
	return FetchResult{kind: tooLarge}
}

// Read は、取得の結果をリポジトリポリシーの状態に翻訳する。
// 文書の読み方を受け取るのは、文書を読むのが取得する GitHub Client でもこの package でもなく、書式の読み取りであるため（Lambda Design の「Logical Components」）。
func (r FetchResult) Read(readDocument func(document string) State) State {
	switch r.kind {
	case fetchedDocument:
		return readDocument(r.document)
	case notFound:
		return PolicyNotFound()
	case notFile:
		return PolicyNotFile()
	case tooLarge:
		return PolicyTooLarge()
	case uninitialized:
	}
	return State{}
}
