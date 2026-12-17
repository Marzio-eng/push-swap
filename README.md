# push-swap

Deux programmes en Go, sans dépendance externe :

- **push-swap** affiche une liste d'instructions qui trie une pile d'entiers ;
- **checker** rejoue une liste d'instructions et vérifie que la pile est triée.

Dans le contexte du projet, les entiers sont des `EventRecordID` Windows à
remettre dans l'ordre. Une valeur non entière ou en double signale un export
corrompu : elle est refusée avec `Error`.

## Compiler et tester

```sh
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
go test ./...
```

## Utiliser

```sh
ARG="4 67 3 87 23"
./push-swap "$ARG"                      # affiche les instructions
./push-swap "$ARG" | wc -l              # les compte
./push-swap "$ARG" | ./checker "$ARG"   # OK
```

## Structure

| Dossier | Rôle |
|---|---|
| `cmd/push-swap`, `cmd/checker` | points d'entrée |
| `internal/parser` | lecture et validation des entiers et des instructions |
| `internal/stack` | piles a et b, les 11 instructions |
| `internal/solver` | calcul de la liste d'instructions |

## Algorithme

Les valeurs sont d'abord remplacées par leur rang : `40 -5 12` devient `2 0 1`.

**Jusqu'à 7 éléments** : parcours en largeur (BFS). Depuis l'état initial, on
essaie les 11 instructions, puis les 11 suivantes depuis chaque nouvel état, etc.
Les états sont visités par nombre d'instructions croissant, donc la première
solution trouvée est la plus courte possible. Il y a (n+1)! états : 40 320 pour
7 éléments, ce qui devient trop lent au-delà.

**Plus de 7 éléments** : méthode gloutonne.

1. Trouver la plus longue suite croissante de `a` (la pile étant circulaire). Ces
   éléments restent dans `a`, tous les autres partent dans `b`.
2. Pour chaque élément de `b`, calculer le nombre de rotations nécessaires pour
   l'insérer à sa place dans `a`, en comptant les mouvements communs (`rr`, `rrr`)
   une seule fois. Ramener le moins coûteux, puis recommencer.
3. Tourner `a` pour mettre le plus petit élément au sommet.

Le résultat est court, mais ce n'est pas forcément le minimum.

Mesures sur des piles aléatoires :

| Taille | Moyenne | Maximum observé |
|---|---|---|
| 5 | 4 | 7 |
| 100 | 520 | 578 |
| 500 | 4419 | 4801 |

## Choix

- Les nombres peuvent être passés en un ou plusieurs arguments.
- `checker` tolère les lignes vides en fin d'entrée, car `echo -e "sa\npb\n"` en
  ajoute une. Une ligne vide au milieu est une erreur.
- Une instruction impossible, comme `pa` avec `b` vide, ne fait rien.
- En cas d'erreur, le code de sortie est 1.
