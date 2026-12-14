# keybinds

TUI leve para consultar e executar os atalhos do Hyprland no Arch Linux.
Lê os binds ativos com `hyprctl binds -j`, cruza comentários do
`~/.config/hypr/hyprland.conf` e mostra uma tabela pesquisável.

- Bubble Tea (Elm), Lip Gloss e Bubbles.
- Apenas cores ANSI 16: herda o tema do terminal (Tokyo Night, Catppuccin, Gruvbox, Nord, Pywal…).
- `Enter` executa o atalho com `hyprctl dispatch`.

## Instalação em uma linha

Com o GitHub CLI autenticado (`gh auth login`):

```sh
gh api repos/floatingskies/keybinds/contents/install.sh -H "Accept: application/vnd.github.raw" | sh
```

O script baixa o código, compila e instala o binário em `~/.local/bin`.
Ele avisa se essa pasta não estiver no `PATH`. O repositório é privado, por
isso o comando usa `gh`; quando ele for público, também funciona:

```sh
curl -fsSL https://raw.githubusercontent.com/floatingskies/keybinds/main/install.sh | sh
```

## Compilar e instalar

Precisa de Go 1.24.2 ou mais novo.

```sh
make build                 # gera bin/keybinds
make install               # instala em /usr/local/bin (pede sudo)
make install PREFIX=$HOME/.local   # instala em ~/.local/bin
make run
```

Dependência de sistema: `hyprctl` (vem com o Hyprland).

## Atalhos

| Tecla | Ação |
| --- | --- |
| `Enter` | executar o atalho selecionado |
| `j`/`k`, setas | navegar |
| `g`/`G` | topo / fim |
| `/` | filtrar por modificador, tecla, dispatcher ou descrição |
| `R` | recarregar os binds |
| `Esc` | limpar filtro, fechar diálogo |
| `q`, `Ctrl+C` | sair |

O Hyprland 0.5x reporta alguns binds como callbacks com argumento de índice.
Eles aparecem na tabela, mas `Enter` mostra um aviso em vez de despachar.

## Hyprland

```ini
windowrulev2 = float, class:^(keybinds)$
windowrulev2 = size 1100 700, class:^(keybinds)$
windowrulev2 = center, class:^(keybinds)$
windowrulev2 = suppressevent maximize, class:^(keybinds)$

bind = SUPER SHIFT, K, exec, foot -a keybinds -e keybinds
```

Para Alacritty, use `alacritty --class keybinds -e keybinds`.
O valor de `class:` precisa ser igual ao app-id do terminal.

Se a sua versão do Hyprland avisar que `windowrulev2` é antigo, use a sintaxe
equivalente dela; os nomes das regras são os mesmos.

## Waybar

Em `~/.config/waybar/config`:

```json
"custom/keybinds": {
    "format": "󰌌",
    "tooltip": true,
    "tooltip-format": "keybinds",
    "on-click": "foot -a keybinds -e keybinds"
}
```

Inclua `"custom/keybinds"` em `modules-right` (ou `modules-left`).
No `style.css`:

```css
#custom-keybinds {
    padding: 0 10px;
    color: @foreground;
}

#custom-keybinds:hover {
    background: @background-alt;
}
```

Troque `@foreground` e `@background-alt` pelas cores do seu tema.
