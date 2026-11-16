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

### Máquina virtual

Por defecto golox recorre el árbol. Con `--vm` compila el programa a bytecode y lo corre en una máquina virtual.

```sh
go run . --vm examples/climbing-stairs.lox
```

Con `--bytecode` compila y muestra las instrucciones, sin ejecutar. Cada función aparece aparte, después del programa.

```sh
$ echo 'var a = 1; while (a < 3) a = a + 1;' > /tmp/a.lox
$ go run . --bytecode /tmp/a.lox
0000 CONST 1
0003 DEFINE_GLOBAL a
0006 GET_GLOBAL a
0009 CONST 3
0012 LT
0013 JUMP_IF_FALSE -> 0030
0016 GET_GLOBAL a
0019 CONST 1
0022 ADD
0023 SET_GLOBAL a
0026 POP
0027 JUMP -> 0006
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

## Clases y defer

### Clases

```lox
class A { init(x) { this.x = x; } hola() { print "A " + this.x; } }
class B < A { hola() { super.hola(); print "B"; } }
B("uno").hola(); // A uno, B
```

- **Clases e instancias**: `LoxClass` guarda sus métodos y su superclase. Llamar a la clase crea una `LoxInstance`, con un `map` de campos, y corre `init` si existe. `obj.x` busca primero en los campos y después en los métodos, y si no está en la clase sube a la superclase.
- **this**: al sacar un método de una instancia, `bind` arma un entorno nuevo con `this` entre la llamada y el closure del método. Así el método queda atado a esa instancia, aunqu se guarde en una variable y se llame después.
- **super**: es otro entorno por encima del de `this`, con la superclase de la clase donde se escribió el método, no la de la instancia. Si no, un `super` en un método heredado se llamaría a sí mismo.
- **init**: siempre devuelve la instancia, aunque termine con un `return;`. El resolver rechaza `init` con `return valor`, `this` o `super` afuera de una clase, `super` sin superclase y `class A < A`.

### defer

- **Cómo lo hicimos**: el `Interpreter` lleva una lista de llamadas pendientes. `LoxFunction.Call` guarda la lista de quien la llamó, corre el cuerpo con una vacía y al final `runDeferred` las corre de la última a la primera, haya terminado por un `return`, por un error o sin nada. Si una llamada diferida falla, su error reemplaza al de la función.
- **En la VM**: `DEFER` guarda la función y sus argumentos en el frame. `RETURN` corre las llamadas guardadas antes de sacar el frame, y ante un error se cierran los frames abiertos del más nuevo al más viejo, cada uno corriendo las suyas.

## Del tree-walk al bytecode

La idea fue sumar una etapa, no reescribir. Scanner, parser y resolver son los mismos, y recorrer el árbol sigue siendo lo que pasa por defecto.

- **Compilamos desde el árbol**: el libro compila mientras parsea, en una sola pasada. Nosotros ya teníamos el árbol, así que el compilador es otro recorrido, con la misma forma que el `Interpreter`, en vez de ejecutar cada nodo, escribe las instrucciones que lo ejecutan.
- **Misma semántica**: la VM usa las mismas funciones del intérprete para operar (`unaryOperation`, `binaryOperation`, `isTruthy`) y da los mismos mensajes de error.
- **De a etapas**: expresiones, locales, control de flujo, funciones, closures, clases y `defer`. Los tests del intérprete corren en los dos backends, y mientras la VM no soportaba algo, ese caso se salteaba en vez de fallar.
- **Decisiones propias**: los operandos son de dos bytes y los saltos van a una dirección absoluta, así el `while` vuelve con un `JUMP` común y no hace falta un `LOOP`. `and` y `or` usan un salto que deja el operando si corta. `defer` guarda la llamada en el frame y la corre al volver, o al cerrar el frame por un error.
- **Lo que Go ya resuelve**: no hicimos tabla hash ni recolector de basura, usamos `map` y el GC de Go.

## Benchmarks

En `benchmarks/` hay cinco programas que comparan golox contra [plox](https://github.com/FdelMazo/plox) y contra clox, el intérprete en C de [Crafting Interpreters](https://github.com/munificent/craftinginterpreters).

```sh
./benchmarks/run.sh
```

La primera vez clona y arma plox y clox adentro de `benchmarks/`. Hace falta tener `go`, `git`, `uv`, `make` y `gcc`.

| programa | qué mide | golox | golox `--vm` | plox | clox |
|---|---|---:|---:|---:|---:|
| `fib.lox` | `fib(23)` recursivo, llamadas a función | 0.062s | 0.021s | 2.680s | 0.006s |
| `loops.lox` | dos `for` anidados, 100 mil vueltas | 0.080s | 0.026s | 4.123s | 0.007s |
| `closures.lox` | 100 mil llamadas a un contador | 0.166s | 0.052s | 7.184s | 0.014s |
| `scopes.lox` | variables 4 bloques padre arriba | 0.081s | 0.029s | 4.364s | 0.005s |
| `strings.lox` | 20 mil concatenaciones | 0.132s | 0.071s | 1.338s | 0.228s |

Medido con el `time` de bash, una corrida por programa.

- golox es unas 50 vecs más rápido que plox. Los dos recorren el árbol igual, la diferencia es Go contra Python.
- clox es entre 10 y 16 veces más rápido que golox. Para ver si eso viene del bytecode o de C contra Go, separamos las dos cosas:
  - golox contra golox `--vm`, mismo lenguaje, árbol contra bytecode: el bytecode es unas 3 veces más rápido.
  - golox `--vm` contra clox, los dos bytecode, Go contra C. clox sigue ganando por 3.5 a 6 veces. Esto se puede deber a que guarda los valores en un `struct` de C, y nosotros en `any`, que hay que convertir al tipo real en cada operación.
  - La diferencia viene de las dos cosas, un poco más de C contra Go que del bytecode. Lo confirmamos con la mediana de 10 corridas, y el arranque de cada intérprete (2 a 3 ms con un programa vacío) no cambia las proporciones.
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

Hay un archivo de tests por etapa del intérprete, y uno para el bytecode. Cada uno es una tabla de casos: una entrada y lo que tiene que salir.

```sh
go test ./...
```

| archivo | qué prueba |
|---|---|
| `scanner_test.go` | tokens, palabras reservadas contra identificadores (`or orquidea`), comentarios, números de línea |
| `parser_test.go` | el árbol impreso, como lo muestra `--parsing`: precedencia, asociatividad, `else`, `for`, funciones |
| `resolver_test.go` | programas que tiene que rechazar, como `var a = a;`, y válidos que no, como redeclarar una global |
| `interpreter_test.go` | resultados de operaciones, funciones y closures, incluido el bug de closures, y errores al ejecutar. Cada caso corre dos veces, recorriendo el árbol y en la VM |
| `bytecode_test.go` | las instrucciones que muestra `--bytecode`, y límites de la VM como un salto que no entra en dos bytes o una recursión infinita |

- Los tests del intérprete no miran lo que imprime `print`. Guardan el resultado en una variable global `result` y la leen desde el entorno global.
- Los de errores chequean el tipo de error (`ScanError`, `ParseError`, `ResolveError` o `RuntimeError`) y no el texto del mensaje, así los mensajes se pueden cambiar sin romper los tests.
