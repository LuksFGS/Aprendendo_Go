// Para começar, devemos criar um package
package main

// Não se esqueça, para rodar o código, você deve abrir um terminal e utilizar o comando "go run NOME_DO_ARQUIVO.go"
// Neste caso é "go run commands.go"

// Agora a gente importa a lib "fmt" para poder fazer o print
import "fmt"

// Agora criamos a função principal, neste caso ele é o main, vou usar ele para chamar as outras funções
func main() {

	// Este é o comando básico para print
	fmt.Println("Hello, World!")

	//	Também podemos fazer o print junto com variáveis
	var numeros int = 20
	fmt.Println(numeros)

	// Podemos facilitar a escrita de variaveis com o uso do := no lugar do var
	varSubstituido := "O var foi substituido por :="
	fmt.Println(varSubstituido)

	// Além disso, podemos fazer multiplas variaveis em uma linha só
	primeiraVar, segundaVar := "Primeira", "Segunda"

	// Para printar em linhas diferentes, podemos utilizar o + para printar mais de uma variavel na mesma linha
	fmt.Print(primeiraVar + " String também entra com o + " + segundaVar)

	// Para quebrar a linha num print temos duas alternativas, usar o `` ou \n na string, e adicionand uma vírgula, podemos chamar variaveis e strings novamente
	fmt.Println(`
Agora Posso escrever aqui
e continuar,`, "e aqui podemos chamar o Var novamente: "+primeiraVar)

	// Podemos facilmente chamar uma função dentro de outra, exemplo abaixo:
	printTest()

}

// Aqui foi criado uma nova Função chamada printTest, ela foi a última chamada do main, lá está um exemplo de como ela pode ser chamada
func printTest() {

	// Este é o comando básico para print novamente, apenas para mostrar ele lá
	fmt.Println("\n Print da função!!")

}
