# web

El frontend de asp-go. Es una app hecha con **Vue 3 + TypeScript**, estilada con **Tailwind** y empaquetada con **Vite**. Habla con la API en Go y nada más.

## Cómo levantarlo

```sh
pnpm install   # solo la primera vez
pnpm dev       # http://localhost:5173
```

Otros comandos que vas a usar: `pnpm build` (compila y revisa tipos), `pnpm lint` y `pnpm format`.

## La idea en una frase

Cada cosa vive en un solo lugar, y cada capa solo le habla a la de al lado:

```
página  →  api  →  backend (Go)
```

Una página pide datos a través de `api/`, y `api/` es la única que sabe cómo hablar con el servidor.

## Qué hay en `src/`

| Carpeta | Para qué sirve |
|---|---|
| `pages/` | Una pantalla por archivo. Cada una corresponde a una ruta. |
| `router/` | Define qué URL muestra qué página. Todas se cargan "bajo demanda" para que la app abra rápido. |
| `assets/` | Imágenes, fuentes y el CSS global (aquí entra Tailwind). |
| `main.ts` | El punto de entrada: arranca Vue y conecta el router. |

Y a medida que el proyecto las necesite, aparecen estas:

| Carpeta | Cuándo aparece |
|---|---|
| `api/` | Con el primer endpoint. Aquí vive el cliente HTTP y los tipos de lo que responde el backend. |
| `components/` | Con la primera pieza reutilizable (una Card, una Table, un Badge). |
| `lib/` | Con el primer helper suelto, como formatear una fecha. |

No creamos carpetas vacías "por si acaso". Una carpeta existe cuando tiene algo adentro.

## Reglas simples

- **Los componentes no llaman a la API directamente.** Siempre pasan por `api/`.
- **Todo está tipado.** Lo que devuelve el backend tiene su tipo en TypeScript. Nada de `any`.
- **Solo Tailwind.** Sin Bootstrap ni librerías de componentes. Si necesitas un botón, se construye una vez en `components/` y se reutiliza.
- **Componentes con `<script setup lang="ts">`**, sin la sintaxis antigua de Vue (Options API).
- **Sin URLs ni claves escritas en el código.** Van en variables de entorno que empiezan con `VITE_`.


