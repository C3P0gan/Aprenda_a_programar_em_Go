# Para saber mais: Go vs JavaScript

Comparar uma linguagem de programação com outra é fundamental para entender as diferentes abordagens e paradigmas que cada um oferece, ajudando a escolher a ferramenta mais adequada para um determinado problema.
Essa comparação ilumina as vantagens e desvantagens espercíficas de cada linguagem, como a flexibilidade e a simplicidade de linguagens dinamicamente tipadas como Go.

Vamos analisar o código do [curso Lógica de programação: mergulhe em programação com JavaScript](https://cursos.alura.com.br/course/logica-programacao-mergulhe-programacao-javascript):
```javascript
alert('Boas-vindas ao jogo do número secreto');
let numeroMaximo = 1000;
let numeroSecreto = parseInt(Math.random() * numeroMaximo + 1);
console.log(numeroSecreto);
let chute;
let tentativas = 1;

// enquanto chute não for igual ao n.s.
while (chute != numeroSecreto) {
    chute = prompt(`Escolha um número entre 1 e ${numeroMaximo}`);
    // se chute for igual ao número secreto
    if (chute == numeroSecreto) {
        break;
    } else {
        if (chute > numeroSecreto) {
            alert(`O número secreto é menor que ${chute}`);
        } else {
            alert(`O número secreto é maior que ${chute}`);
        }
        // tentativas = tentativas + 1;
        tentativas++;
    }
}

let palavreTentativa = tentativas > 1 ? 'tentativas': 'tentativa';
alert(`Isso aí! Você descobriu o número secreto ${numeroSecreto} com ${tentativas} ${palavraTentativa}.`);
```

Agora, vou te mostrar esse mesmo projeto feito em Go:
```go
package main

import (
    "fmt",
    "math/rand",
    "strconv",
    "time"
)

func main() {
    fmt.Println("Boas-vindas ao jogo do número secreto")
    numeroMaximo := 1000
    rand.Seed(time.Now().UnixNano())
    numeroSecreto := rand.Intn(numeroMaximo) + 1
    fmt.Printf("Número secreto (para debug): %d\n", numeroSecreto)
    var chute int
    tentativas := 1

    for {
        fmt.Printf("Escolha um número entre 1 e %d: ", numeroMaximo)
        var input string
        fmt.Scanln(&input)
        chute, _ = strconv.Atoi(input)

        if chute == numeroSecreto {
            break
        } else {
            if chute > numeroSecreto {
                fmt.Printf("O número secreto é menor que %d\n", chute)
            } else {
                fmt.Printf("O número secreto é maior que %d\n", chute)
            }
            tentativas++
        }
    }

    palavraTentativa := "tentativa"
    if tentativas > 1 {
        palavraTentativa = "tentativas"
    }
    fmt.Printf("Isso aí! Você descobriu o número secreto %d com %d %s\n", numeroSecreto, tentativas, palavraTentativa)
}
```

A tradução do código de JavaScript para Go mostra como conceitos similares são implementados de maneiras diferentes devido às diferenças fundamentais nas linguagens.
Go é mais estrito em termos de tipagem e compilação, enquanto JavaScript é mais flexível e dinamicamente tipado.

## Quadro de conceitos similares e principais diferenças

| Aspecto | JavaScript | Go |
| :------ | :--------- | :- |
| Declaração de Variáveis | `let` ou `var` | `:=` para inferência de tipo, `var` para declaração explícita |
| Entrada/Saída | `alert` para mensagens, `prompt` para entrada | `fmt.Println` para mensagens, `fmt.Scanln` para entrada |
| Conversão de Tipos | `parseInt` para converter strings para números| `strconv.Atoi` para converter strings para números |
| Gerador de Números Aleatórios | `Math.random` | `rand.Intn` após definir uma seed com `rand.Seed` |
| Estruturas de Controle | `while` para laços de repetição, `if` para condicionais | `for` para laços de repetição, `if` para condicionais |
| Tipagem | Dinâmica, não precisa declarar o tipo das variáveis explicitamente | Estática, os tipos das variáveis precisam ser conhecidos em tempo de compilação |
| Compilação | Interpretada (executada diretamente no navegador ou em ambientes como Node.js | Compilada (transformada em código binário executável antes de rodar) |
| Mensagens e Prompts | Usa funções globais como `alert` e `prompt` | Usa pacotes padrão como `fmt` para entrada e saída |
| Gerenciamento de Pacotes | `require`/`import` para incluir módulos | `import` para incluir pacotes |

## Uma visão mais profunda sobre Go e JavaScript em apenas um JSON

```json
{
    "Data_de_lançamento": {
        "JavaScript": "Foi lançado em 1995 por Brendan Eich enquanto trabalhava na Netscape Communications Corporation.",
        "Go": "Foi lançado em 2009 por Robert Griesemer, Rob Pike e Ken Thompson na Google."
    },
    "Paradigma": {
        "JavaScript": "Multiparadigma, suportando programação funcional, imperativa e orientada a objetos.",
        "Go": "Principalmente imperativa e concorrente, com ênfase em simplicidade e eficiência."
    },
    "Uso_Primário": {
        "JavaScript": "Principalmente usado para desenvolvimento em web front-end, mas também back-end com Node.js.",
        "Go": "Usado para desenvolvimento back-end, sistemas de rede e software de infraestrutura."
    },
    "Gerenciamento_de_Memória": {
        "JavaScript": "Gerenciamento automático de memória com coleta de lixo.",
        "Go": "Gerenciamento automático de memória com coleta de lixo, mas com mais controle explícito sobre alocação e desalocação."
    },
    "Concorrência": {
        "JavaScript": "Suporta concorrência através de eventos e callbacks (assíncrono) com promises e async/await.",
        "Go": "Possui suporte nativo à concorrência com goroutines e canais, projetado para facilitar a escrita de código concorrente."
    },
    "Tipos_de_Dados": {
        "JavaScript": "Dinamicamente tipada com suporte a tipos primitivos como string, number, boolean, null, indefined, e objetos.",
        "Go": "Estaticamente tipada com suporte a tipos primitivos como int, float, bool, string, além de tipos compostos como structs, slices, maps e interfaces."
    },
    "Ecossistema": {
        "JavaScript": "Extenso ecossistema de bibliotecas e frameworks como React, Angular, Vue.js para front-end, e Express para back-end.",
        "Go": "Crescente ecossistema de bibliotecas e frameworks como Gin, Beego, Echo para desenvolvimento web e outras aplicações."
    },
    "Erro_Manuseio": {
        "JavaScript": "Tratamento de erros com try/catch e gerenciamento de erros assíncronos com promises e async/await.",
        "Go": "Tratamento de erros explícito com retornos de erro, promovendo uma verificação de erros mais rigorosa."
    },
    "Suporte_a_Modulos": {
        "JavaScript": "Suporte a módulos com ES6 import/export e CommonJS require/module.exports.",
        "Go": "Suporte a módulos com o sistema de pacotes go modules, facilitando a gestão de dependências."
    },
    "Desempenho": {
        "JavaScript": "Interpretado, com otimizações JIT (Just-In-Time) em motores como V8 do Chrome, mas geralmente mais lento que linguagens compiladas.",
        "Go": "Compilado para código nativo, geralmente mais rápido e eficiente em termos de desempenho e uso de recursos."
    },
    "Ferramentas_de_Desenvolvimento": {
        "JavaScript": "Amplo suporte de ferramentas de desenvolvimento como linters (ESLint), gerenciadores de pacotes (npm, Yarn), e bundlers (Webpack).",
        "Go": "Ferramentas integradas robustas como o gofmt, go vet, e um gerenciador de pacotes e dependências integrado."
    },
}
```
