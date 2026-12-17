# push-swap

Projet en Go avec deux programmes :

- **push-swap** affiche les instructions pour trier une pile d'entiers
- **checker** exécute des instructions et dit si la pile est triée (`OK` ou `KO`)

## Lancer le projet

```sh
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
go test ./...

ARG="4 67 3 87 23"
./push-swap "$ARG" | ./checker "$ARG"
```

## Algorithme

**Jusqu'à 7 nombres** : un BFS teste toutes les possibilités, donc la solution
est la plus courte.

**Plus de 7 nombres** :

1. on garde dans `a` la plus longue suite croissante et on envoie le reste dans `b`
2. on remet les nombres dans `a`, en prenant toujours celui qui coûte le moins de rotations
3. on tourne `a` pour avoir le plus petit en haut

Dans ce cas le résultat est court mais pas forcément le minimum.

Nombre d'instructions sur 200 tirages aléatoires :

| Taille | Moyenne | Maximum |
|---|---|---|
| 5 | 4 | 8 |
| 100 | 535 | 606 |
| 500 | 4436 | 4812 |
