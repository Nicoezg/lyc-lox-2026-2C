# golox

## Cómo usarlo

### REPL

```sh
go run .
```

Cada línea se ejecuta al apretar Enter y cada instrucción termina en `;`.  Ctrl-D para salir.

### Ejemplo

En `examples/climbing-stairs.lox` está resuelto el problema 70 de LeetCode, [Climbing Stairs](https://leetcode.com/problems/climbing-stairs/): de cuántas formas se puede subir una escalera de `n` escalones, subiendo de a 1 o de a 2. Tiene una versión recursiva y una con un `for`, y chequea los casos del enunciado.

```sh
go run . examples/climbing-stairs.lox
```

## Diferencias de la implementación

Comparado con [plox](https://github.com/FdelMazo/plox):

- **Errores**: Go no tiene excepciones. En vez de levantar una, cada función devuelve un `error`, y el que la llama lo chequea y lo devuelve. Por eso hay tantos `if err != nil` en el código.
- **return**: `returnSignal` implementa la interfaz `error`, así sigue el mismo camino que los errores: cada `execute` lo devuelve sin mirarlo, hasta que la llamada a la función lo ataja y saca el valor. Es la misma lógica que un error, aunque pueda confundir.
- **Restaurar el entorno**: al salir de un bloque hay que volver al entorno padre, aunque haya un error o un `return` en el medio. plox lo hace con `try/finally`. Nosotros usamos `defer`, que corre cuando termina `executeBlock`, salga por donde salga.
- **Nodos del árbol**: en plox las clases heredan de `Expr` o `Stmt`. Go no tiene herencia, así que usamos una interfaz con un método vacío (`expr()` o `stmt()`). Solo los tipos que lo implementan cuentan como expresión o instrucción, y el compilador rechaza los que no.
- **Valores**: en Python todo valor ya es un objeto. Nosotros los guardamos en `any`, y cada vez que operamos preguntamos el tipo real, por ejemplo con `left.(float64)`. Eso hace la función `numbers(left, right)`.
- **Qué se puede llamar**: en plox una función es cualquier objeto con `__call__`, y se chequea con `callable()`. Nosotros definimos la interfaz `Callable`, con `Arity`, `Call` y `String`. Si más adelante se suman funciones nativas o clases, solo tienen que cumplirla.
- **Números**: plox usa el `str()` de Python e imprime `67.0`. Nosotros imprimimos `67`, sin el decimal.
- **%**: en plox, `-7 % 3` da `2`, porque Python toma el signo del divisor. Nosotros seguimos a `math.Mod` de Go, que toma el signo del dividendo y da `-1`.
- **REPL**: plox imprime el valor de la última instrucción aunque no haya `print`. Acá, como en el libro, solo se ve lo que imprime `print`.
- **defer**: no existe en Lox ni en plox, lo sumamos copiando el de Go. `defer f(x);` evalúa `f` y `x` en ese momento, y la llamada corre cuando termina la función, del último `defer` al primero. Corre también si la función sale por un `return` o por un error. Solo se puede diferir una llamada, y solo adentro de una función.
- **Igualdad**: el libro dice que valores de distinto tipo nunca son iguales. En plox, `true == 1` da `true`, porque en Python `bool` es un subtipo de `int` y `True == 1`. Acá da `false`, porque Go al comparar dos `any` también compara el tipo.

## Benchmarks

En `benchmarks/` hay cinco programas que comparan golox contra [plox](https://github.com/FdelMazo/plox) y contra clox, el intérprete en C de [Crafting Interpreters](https://github.com/munificent/craftinginterpreters).

```sh
./benchmarks/run.sh
```

La primera vez clona y arma plox y clox adentro de `benchmarks/`. Hace falta tener `go`, `git`, `uv`, `make` y `gcc`.

| programa | qué mide | golox | plox | clox |
|---|---|---:|---:|---:|
| `fib.lox` | `fib(23)` recursivo, llamadas a función | 0.055s | 2.796s | 0.005s |
| `loops.lox` | dos `for` anidados, 100 mil vueltas | 0.077s | 4.120s | 0.006s |
| `closures.lox` | 100 mil llamadas a un contador | 0.079s | 4.546s | 0.013s |
| `scopes.lox` | variables 4 bloques padre arriba | 0.080s | 4.257s | 0.006s |
| `strings.lox` | 20 mil concatenaciones | 0.064s | 1.256s | 0.218s |

Medido con el `time` de bash, una corrida por programa.

- golox es unas 50 vecs más rápido que plox. Los dos recorren el árbol igual, la diferencia es Go contra Python.
- clox es unas 10 veces más rápido que golox, por ser bytecode en vez de un árbol.
- Con cadenas golox le gana a clox: clox guarda cada cadena nueva en una tabla y la recorre entera para hashearla, en Go concatenar es solo copiar.

### Por etapa del desarrollo

Los mismos programas, corridos con golox compilado en tres commits del historial.

| programa | control de flujo (`d2fce91`) | funciones (`b30fa39`) | resolver (`5f358e1`) |
|---|---:|---:|---:|
| `fib.lox` | no corre, no hay `fun` | 49 ms | 55 ms |
| `closures.lox` | no corre, no hay `fun` | 73 ms | 83 ms |
| `loops.lox` | 72 ms | 67 ms | 68 ms |
| `scopes.lox` | 94 ms | 85 ms | 77 ms |
| `strings.lox` | 57 ms | 57 ms | 57 ms |

- El resolver no hizo más rápido todo. Se agregó para arreglar el bug de closures, no por velocidad.
- En `scopes.lox` mejoró: las variables están varios entornos padre arriba, y antes había que buscar el nombre subiendo de a un entorno. Ahora va directo a la distancia que calculó el resolver.
- En `fib.lox` y `closures.lox` empeoró: cada acceso a una variable busca primero en `locals` y después en el entorno. Para `n`, que está en el entorno actual, antes alcanzaba con una sola búsqueda.
- En `loops.lox` y `strings.lox` casi no cambia.

## Tests

Hay un archivo de tests por etapa del intérprete. Cada uno es una tabla de casos: una entrada y lo que tiene que salir.

```sh
go test ./...
```

| archivo | qué prueba |
|---|---|
| `scanner_test.go` | tokens, palabras reservadas contra identificadores (`or orquidea`), comentarios, números de línea |
| `parser_test.go` | el árbol impreso, como lo muestra `--parsing`: precedencia, asociatividad, `else`, `for`, funciones |
| `resolver_test.go` | programas que tiene que rechazar, como `var a = a;`, y válidos que no, como redeclarar una global |
| `interpreter_test.go` | resultados de operaciones, funciones y closures, incluido el bug de closures, y errores al ejecutar |

- Los tests del intérprete no miran lo que imprime `print`. Guardan el resultado en una variable global `result` y la leen desde el entorno global.
- Los de errores chequean el tipo de error (`ScanError`, `ParseError`, `ResolveError` o `RuntimeError`) y no el texto del mensaje, así los mensajes se pueden cambiar sin romper los tests.
