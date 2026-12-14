# arch-ops-keybinds

TUI leve para consultar e executar os atalhos do Hyprland no Arch Linux.
Lê os binds ativos com `hyprctl binds -j`, cruza comentários do
`~/.config/hypr/hyprland.conf` e mostra uma tabela pesquisável.

- Bubble Tea (Elm), Lip Gloss e Bubbles.
- Apenas cores ANSI 16: herda o tema do terminal (Tokyo Night, Catppuccin, Gruvbox, Nord, Pywal…).
- `Enter` executa o atalho com `hyprctl dispatch`.

## Compilar e instalar

Precisa de Go 1.24.2 ou mais novo.

```sh
make build                 # gera bin/arch-ops-keybinds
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
windowrulev2 = float, class:^(arch-ops-keybinds)$
windowrulev2 = size 1100 700, class:^(arch-ops-keybinds)$
windowrulev2 = center, class:^(arch-ops-keybinds)$
windowrulev2 = suppressevent maximize, class:^(arch-ops-keybinds)$

bind = SUPER SHIFT, K, exec, foot -a arch-ops-keybinds -e arch-ops-keybinds
```

Para Alacritty, use `alacritty --class arch-ops-keybinds -e arch-ops-keybinds`.
O valor de `class:` precisa ser igual ao app-id do terminal.

Se a sua versão do Hyprland avisar que `windowrulev2` é antigo, use a sintaxe
equivalente dela; os nomes das regras são os mesmos.

## Waybar

Em `~/.config/waybar/config`:

```json
"custom/arch-ops-keybinds": {
    "format": "󰌌",
    "tooltip": true,
    "tooltip-format": "arch-ops keybinds",
    "on-click": "foot -a arch-ops-keybinds -e arch-ops-keybinds"
}
```

Inclua `"custom/arch-ops-keybinds"` em `modules-right` (ou `modules-left`).
No `style.css`:

```css
#custom-arch-ops-keybinds {
    padding: 0 10px;
    color: @foreground;
}

#custom-arch-ops-keybinds:hover {
    background: @background-alt;
}
```

Troque `@foreground` e `@background-alt` pelas cores do seu tema.
