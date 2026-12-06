# Conways game of life, in the terminal, in golang!

## what makes this different from regular conways game of life?

this version of game of life lets you choose the birth and death conditions! simply enter in the birth and survival conditions!

for info on rulestrings, check out [LifeWiki](https://conwaylife.com/wiki/Main_Page)

## how to install
### DISCALIMER: theres probably a way to do this better than i know of

install [go](https://go.dev/doc/install)

clone the repository:
```
git clone https://github.com/JDM222012/GOnways_game_of_life
cd GOnways_game_of_life
```
if you'd like to use this program on your entire machine, install the program to /usr/bin (or any other dir on your PATH):
```
sudo go build -o /usr/bin/gonways
```

if not, run the program inside the folder only by running:
```
go run .
```
