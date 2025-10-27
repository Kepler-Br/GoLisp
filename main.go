package lisp

type TokenType int

const (
	TokenTypeSymbol TokenType = iota // 0
	TokenTypeList
)

type Token interface {
	GetTokenType() TokenType
}

type TokenList struct {
	tokens []Token
}

func (v TokenList) GetTokenType() TokenType {
	return TokenTypeList
}

type TokenSymbol string

func (v TokenSymbol) GetTokenType() TokenType {
	return TokenTypeSymbol
}

func Tokenize(program string) []Token {
	//runes := []rune(program)
	//
	//tokens := make([]Token, 0)
	//
	//for _, runeSymbol := range runes {
	//
	//}

	return []Token{
		TokenList{
			tokens: []Token{
				TokenSymbol("define"),
				TokenSymbol("number"),
				TokenSymbol("42"),
			},
		},
		TokenList{
			tokens: []Token{
				TokenSymbol("display"),
				TokenSymbol("number"),
			},
		},
	}
}

func main() {
	program := `
(define number "42")
(display number)
`
	tokens := Tokenize(program)
}
