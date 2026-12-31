# Privacidad

[English](privacy.md) · [Português](privacy.pt-BR.md) · **Español**

Jaywalk no tiene cuenta ni anuncios. Los datos del ratón, el teclado, el portapapeles y los archivos van directamente de un equipo a otro, cifrados, sin servidor externo.

La configuración, el secreto, las claves y el registro permanecen en tu equipo, en `%APPDATA%\jaywalk`, o en `%USERPROFILE%\.jaywalk` con el paquete de Microsoft Store. En la primera ejecución, el paquete copia la configuración del programa instalado. Esta carpeta no se elimina al desinstalar. Contiene las claves de tus equipos: elimínala si ya no la necesitas.

## Estadísticas de uso

Las estadísticas están **desactivadas de forma predeterminada**. El instalador o la ventana pregunta una vez. Todas las funciones están disponibles con ambas respuestas. Para cambiar la elección: **Configuración > Privacidad > Estadísticas anónimas de uso**. Desactivarlas también descarta los datos pendientes de envío. Solo el programa con ventana, en Windows, tiene estadísticas.

Finalidad: número de usuarios, funciones más usadas y problemas más frecuentes.

### Datos enviados

| Evento | Detalles | Valores |
| --- | --- | --- |
| `app_opened` | `role`: función del equipo | `server`, `client` |
| `page_opened` | `page`: página de la ventana | `screens`, `connection`, `settings`, `privacy`, `diagnostics`, `about`, `files` |
| `action` | `action`: acción realizada; `outcome`: resultado | `machine_added`, `machine_deleted`, `files_sent`, `files_pasted`, `paused`, `role_changed`, `updated`; `done`, `failed`, `cancelled` |
| `in_use` | `machines`: número de equipos conectados, una vez al día | `1` a `5`, donde 5 significa 5 o más |
| `problem` | `problem`: tipo de problema, sin el mensaje | `no_server`, `many_servers`, `server_silent`, `wrong_secret`, `other_version`, `not_accepted`, `stopped`, `update_failed`, `settings_failed` |

Cada evento también contiene la hora, las versiones de Jaywalk y de Windows, el idioma de la ventana y un número aleatorio. El número permanece en la memoria y cambia en cada ejecución de Jaywalk.

### Datos que nunca se envían

Texto escrito, posición del puntero, contenido del portapapeles, nombres y contenido de archivos, nombres y direcciones de los equipos, claves y secretos, mensajes de error y cualquier identificador del usuario o del equipo.

### Destino

[Aptabase](https://aptabase.com), un servicio de estadísticas de código abierto, en servidores de la Unión Europea. Aptabase usa la dirección de la conexión para determinar el país y la región, y no almacena la dirección. Para contar los usuarios por día, convierte la dirección en un código, con un secreto que cambia cada día y después se elimina. A partir de entonces, el código no se puede asociar a una persona ni a otro día. Los eventos se almacenan hasta 5 años. Como son anónimos, no se pueden eliminar individualmente. Consulta la [política de privacidad](https://aptabase.com/legal/privacy) de Aptabase.

El código está en [internal/stats](../internal/stats). Una prueba falla si falta un evento en esta página. Un programa compilado a partir del código fuente no tiene la clave del servicio y no envía nada.

## Otras conexiones

| Destino | Cuándo | Finalidad |
| --- | --- | --- |
| Tus otros equipos | Con Jaywalk en ejecución | Compartir el ratón, el teclado, el portapapeles y los archivos |
| Red local | Con Jaywalk en ejecución | El servidor anuncia su nombre para el descubrimiento. Para desactivarlo: **Configuración > Conexión > Detección en la red** |
| DNS de tu red | Cuando un cliente busca el servidor | Encontrar un servidor registrado en el DNS |
| GitHub | Cada 12 horas, si las actualizaciones están activadas. Nunca en el paquete de Microsoft Store | Encontrar y descargar nuevas versiones |
| `marceloroman.com.br` y GitHub | Cuando ejecutas el comando de instalación | Descargar el script y el programa |

GitHub publica el número de descargas de cada archivo, sin datos de quién lo descargó. Cada script de instalación descarga su propia lista de hashes, así que ese número muestra cuántas veces se usó el script. Los scripts no envían otros datos. Microsoft informa al autor del número de instalaciones y errores de la tienda, según la [declaración de privacidad de Microsoft](https://privacy.microsoft.com/privacystatement).

## Datos que quedan en el equipo

La configuración, las claves, el registro y la lista de los últimos 200 archivos enviados y recibidos quedan en el equipo. La lista está en `files.json`, junto a la configuración. Para limpiarla: **Archivos**, botón de la papelera. Los archivos no se eliminan.

## Preguntas

[Abre una issue](https://github.com/marcelo-roman/jaywalk/issues).
