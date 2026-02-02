# Convención de Formato (.editorconfig)

Este proyecto utiliza **EditorConfig** para mantener un formato de código consistente entre todos los desarrolladores, editores y sistemas operativos.

El objetivo es garantizar uniformidad en el código fuente y evitar diferencias de formato innecesarias en el control de versiones.

---

## Archivo `.editorconfig`

```ini
root = true

[*]
charset = utf-8
end_of_line = lf
insert_final_newline = true
trim_trailing_whitespace = true

[*.go]
indent_style = tab
indent_size = 4

[*.md]
indent_style = space
indent_size = 2
trim_trailing_whitespace = false

[Makefile]
indent_style = tab
```

---

## `root = true`

Indica que este archivo es el **EditorConfig raíz del proyecto**.

Su función es evitar que configuraciones `.editorconfig` definidas en directorios superiores influyan en el formato del proyecto, asegurando que estas reglas sean las únicas aplicadas.

---

## Reglas globales (`[*]`)

Las siguientes reglas se aplican a todos los archivos del proyecto, a menos que sean sobrescritas por una sección más específica.

- `charset = utf-8`  
  Define UTF-8 como codificación estándar.

- `end_of_line = lf`  
  Fuerza el uso de saltos de línea LF para evitar inconsistencias entre sistemas operativos.

- `insert_final_newline = true`  
  Asegura que todos los archivos terminen con una línea en blanco.

- `trim_trailing_whitespace = true`  
  Elimina espacios en blanco al final de las líneas.

---

## Archivos Go (`[*.go]`)

```ini
indent_style = tab
indent_size = 4
```

Go utiliza **tabulaciones** como convención oficial de indentación. Esta configuración es compatible con `gofmt` y con las herramientas estándar del ecosistema Go.

Aunque se define un tamaño de indentación, el uso de tabs reales es prioritario.

---

## Archivos Markdown (`[*.md]`)

```ini
indent_style = space
indent_size = 2
trim_trailing_whitespace = false
```

Para archivos Markdown se utiliza indentación con espacios, ya que mejora la legibilidad del contenido.

No se eliminan los espacios finales debido a que en Markdown pueden ser utilizados para controlar saltos de línea y formato visual.

---

## Makefile (`[Makefile]`)

```ini
indent_style = tab
```

Los archivos `Makefile` requieren tabulaciones para la indentación de reglas y comandos. El uso de espacios puede provocar errores de ejecución.

Esta regla previene fallos comunes relacionados con la sintaxis de Make.

---

## Compatibilidad con editores

EditorConfig es compatible con la mayoría de los editores modernos, ya sea de forma nativa o mediante extensiones:

- Visual Studio Code
- GoLand / IntelliJ IDEA
- Vim / Neovim
- Sublime Text

---

## Alcance

EditorConfig define únicamente reglas de formato. No reemplaza herramientas como:

- `gofmt`, responsable del formateo del código Go
- `golangci-lint`, encargado de validaciones y buenas prácticas

Estas herramientas se complementan entre sí.

---

## Ubicación del archivo

El archivo `.editorconfig` debe ubicarse en la raíz del proyecto, junto a otros archivos de configuración principales como:

```
.editorconfig
Dockerfile
Makefile
go.mod
```

