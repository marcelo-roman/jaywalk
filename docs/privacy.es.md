# Privacidad

[English](privacy.md) · [Português](privacy.pt-BR.md) · **Español**

Jaywalk no tiene cuenta ni anuncios. El ratón, el teclado, el portapapeles y los archivos van directo de un equipo tuyo al otro, cifrados, y nunca pasan por un servidor nuestro ni de nadie.

Lo que sabe se queda en tu equipo, en `%APPDATA%\jaywalk`, o en `%USERPROFILE%\.jaywalk` si lo instalaste desde Microsoft Store. El paquete de la tienda copia la configuración del programa instalado la primera vez que se abre. Desinstalar deja esa carpeta, que tiene las claves de tus equipos: bórrala si ya no la necesitas.

## Estadísticas de uso

Están **desactivadas hasta que digas que sí**. El instalador pregunta, o la ventana pregunta una vez, y todo funciona igual con cualquier respuesta. Cambia de idea cuando quieras en **Configuración > Estadísticas anónimas de uso**: desactivarlas también descarta lo que esperaba para enviarse. Solo las tiene el programa con ventana, en Windows.

Responden a tres preguntas: cuántas personas usan Jaywalk, qué funciones vale la pena mejorar y qué problemas ocurren.

### Todo lo que se envía

| Evento | Detalles | Valores |
| --- | --- | --- |
| `app_opened` | `role`: lo que hace el equipo | `server`, `client` |
| `page_opened` | `page`: la página de la ventana | `screens`, `connection`, `settings`, `about` |
| `action` | `action`: lo que hiciste; `outcome`: cómo terminó | `machine_added`, `machine_deleted`, `files_sent`, `files_pasted`, `paused`, `role_changed`, `updated`; `done`, `failed`, `cancelled` |
| `in_use` | `machines`: cuántos están conectados, una vez al día | `1` a `5`, donde 5 es 5 o más |
| `problem` | `problem`: el tipo de problema, sin su mensaje | `no_server`, `many_servers`, `server_silent`, `wrong_secret`, `other_version`, `not_accepted`, `stopped`, `update_failed`, `settings_failed` |

Cada evento lleva también la hora, las versiones de Jaywalk y de Windows, el idioma de la ventana y un número aleatorio que vive en la memoria y cambia cada vez que se abre Jaywalk.

### Lo que nunca se envía

Lo que escribes, por dónde pasa el ratón, lo que copias, los nombres y el contenido de los archivos, los nombres y las direcciones de tus equipos, claves y secretos, mensajes de error, un identificador tuyo o de tu equipo.

### Adónde va

A [Aptabase](https://aptabase.com), un servicio de código abierto hecho para estadísticas privadas, en servidores de la Unión Europea. Deduce el país y la región de la dirección de la conexión y no guarda la dirección. Para contar cuántas personas usaron el programa en un día, convierte la dirección en un código, con un secreto que cambia cada día y después se borra: a partir de ahí, el código no se puede vincular contigo ni con otro día. Los eventos se guardan hasta 5 años y, como nadie sabe de quién son, no se pueden borrar uno a uno. Consulta su [política de privacidad](https://aptabase.com/legal/privacy).

El código está en [internal/stats](../internal/stats). Una prueba falla si falta un evento en esta página. El programa que compilas desde el código fuente no tiene clave, así que no pregunta ni envía nada.

## Otras conexiones

| A | Cuándo | Por qué |
| --- | --- | --- |
| Tus otros equipos | Con Jaywalk abierto | Para compartir el ratón, el teclado, el portapapeles y los archivos |
| La red local | Con Jaywalk abierto | El equipo que tiene el ratón anuncia su nombre, para que los otros lo encuentren. Desactívalo en **Conexión > Aparecer en la red** |
| El DNS de tu red | Cuando un equipo busca el servidor | Para encontrar un servidor que tu empresa o tú registraron allí |
| GitHub | Cada 12 horas, salvo que desactives las actualizaciones. Nunca en el paquete de Microsoft Store | Para encontrar y descargar versiones nuevas |

GitHub cuenta cuántas veces se descargó cada instalador. Ese número es público y no dice nada sobre quién lo descargó. Microsoft Store da al autor sus propios números de instalaciones y fallos, según la [declaración de privacidad de Microsoft](https://privacy.microsoft.com/privacystatement).

## Preguntas

[Abre una issue](https://github.com/marcelo-roman/jaywalk/issues).
