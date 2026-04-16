# jokenpo

Esse projeto escrito em Go 1.24 funciona como um jogo de Jokenpô onde o usuário enfrenta o computador.

Todas as entradas e saídas são feitas através do stdin. Atualmente, apenas pedra, papel e tesoura são jogadas válidas, mas isso pode ser facilmente estendido ao adicionarmos novas jogadas nos mapas *beats* e *stringToMove* na engine do jogo.

A struct Move possui um método stringer para que seja possível converter os valores do mapa para strings legíveis.

