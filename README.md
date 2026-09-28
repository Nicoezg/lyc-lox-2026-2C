# golox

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
- **Igualdad**: el libro dice que valores de distinto tipo nunca son iguales. En plox, `true == 1` da `true`, porque en Python `bool` es un subtipo de `int` y `True == 1`. Acá da `false`, porque Go al comparar dos `any` también compara el tipo.
