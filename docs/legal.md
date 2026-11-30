# Puerta legal (H-03)

> **ESTADO: ABIERTA. Sin firmar. Esta página no autoriza nada todavía.**
> Mientras la tabla de decisión del final esté vacía, **no se escribe ni una línea de código de
> acceso a ninguna de las tres fuentes** (`AGENTS.md`, "Cuándo parar y preguntar"; `ARRANQUE.md` §0).
> Lo que sigue son hechos observados y preguntas abiertas, no un dictamen jurídico.

## 1. Qué decide esta puerta

`iberdrola-cli` lee **datos privados del titular** a través de interfaces que esas empresas no
publican para terceros (salvo Datadis, que es la plataforma sectorial). Es el mismo carril que
`vodafone-cli` o `renfe-cli`, pero con un dato personal sensible: el consumo eléctrico horario
revela hábitos, presencia en casa y rutinas.

La puerta responde, **fuente por fuente**, a tres preguntas:

1. ¿Permiten sus condiciones de uso que el propio titular acceda a sus datos mediante un cliente
   automatizado que él mismo ejecuta, con sus propias credenciales?
2. ¿Prohíben el acceso automatizado, el scraping o la extracción masiva?
3. ¿Hay algún límite de peticiones, de compartición de credenciales o de uso de la marca que el
   diseño tenga que respetar?

La decisión la firma el propietario del repositorio. Un agente puede investigar, citar y proponer;
no puede cerrar esta puerta.

## 2. Método y límites de esta investigación (leer antes que las citas)

**Hecho observado el 2026-11-30:** los tres dominios oficiales rechazan la descarga directa desde
este entorno:

| URL intentada | Resultado |
|---|---|
| `https://datadis.es/aviso-legal` | HTTP 403 Forbidden (sin snapshot en `web.archive.org`) |
| `https://datadis.es/legal-notice` | HTTP 403 Forbidden |
| `https://www.i-de.es/pwbotfr/home/avisoLegal` | HTTP 503 Service Unavailable |
| `https://www.i-de.es/consumidores/web/guest/aviso-legal` | HTTP 503 Service Unavailable |
| `https://www.iberdrola.es/aviso-legal` | HTTP 403 Forbidden |

Por eso **las citas de la sección 3 son de segunda mano**: provienen de copias indexadas de esas
mismas URL oficiales, recuperadas por un proveedor de búsqueda. Cada cita se marca
`[índice, sin verificar en origen]`. Sirven para saber **qué hay que buscar**, no como prueba
documental.

Consecuencia práctica: **la puerta no se puede cerrar desde este entorno**. Para cerrarla hace falta
una de estas dos cosas, y ninguna la puede hacer un agente por su cuenta:

- que el propietario abra las cinco URL en un navegador normal (un navegador no recibe 403), pegue
  el texto en `docs/legal.md`, o
- habilitar un proveedor de captura remota en `C:\Users\alber\.pi\agent\web-search.json`
  (`fetchRouting.allowRemoteHostedProviders`, o una instancia propia de Firecrawl/Crawl4AI), que es
  un cambio de configuración del entorno y por tanto decisión suya.

## 3. Ficha por fuente

### 3.1 Datadis (Plataforma Datadis C.B.)

**Qué es.** Plataforma creada por las distribuidoras para que el titular consulte sus datos y
**autorice a terceros** a acceder a ellos. Es la fuente más favorable del trío: su razón de ser es
exactamente "tu titular consulta y comparte sus propios datos".

Citas `[índice, sin verificar en origen]` (`https://datadis.es/legal-notice`, `terms-of-use`):

> "The Datadis Platform has been created in order to provide its users with access to the
> information contained in the databases of the different electricity distribution companies. In
> this way, the Platform allows electricity consumers to: (i) consult, in an integrated manner and
> through a single window, the disaggregated information, current and historical, of all the supply
> contracts of which they are the holder and (ii) authorize third parties (eg marketers with whom the
> supply has not been contracted) access to said information."

> "The data will be provided directly by the distribution companies with the sole purpose that you,
> or the people you authorize, can access the information."

> "The data will only be accessible by you or by the people you expressly authorize."

> "The Platform has been established with the purpose of facilitating compliance by the distribution
> companies with their legal obligation to provide you with complete and updated information on the
> electricity consumption of the supply points of which you are the owner. The communication of the
> data referring to your consumption to third parties will be carried out exclusively on the basis of
> your consent."

> "The use of the information by the user must respect all current and applicable regulations, and in
> particular, the regulations on the protection of personal data."

> "As a user of the Datadis Platform, you expressly agree to use the information that you are going to
> access exclusively for the purposes of the Platform and not to carry out any activity, process or
> data processing that could allow you to re-identify the natural persons to whom that information
> may refer."

Y, dirigido al usuario en su propia web (`https://datadis.es/queries`):

> "To consult broader ranges, we suggest you register with DATADIS and access the data through our
> API."

**Lo que no se observó:** ninguna cláusula sobre "medios automatizados", robots, scraping, límite de
peticiones ni prohibición de compartir credenciales. Tampoco se recuperó el texto legal **en
español**: lo citado es la versión indexada en inglés.

**Preguntas abiertas para la firma:**
- ¿El uso de la API con usuario y contraseña del titular desde un binario local encaja en "you, or
  the people you authorize"? El texto lo sugiere; conviene leerlo en español y completo.
- La cláusula de "exclusively for the purposes of the Platform" y la de no re-identificación: ¿cómo
  se leen para un uso estrictamente personal, sin compartir datos?
- ¿Existe límite de peticiones documentado o "API pública" que haya que marcar en la cuenta?

### 3.2 i-DE (distribuidora)

**Qué es.** La distribuidora del grupo. Su área de clientes distingue **perfil Consulta** y **perfil
Avanzado**; el Avanzado existe, literalmente, para descargar datos.

Cita `[índice, sin verificar en origen]` (manual de alta de usuario cliente, `i-de.es`):

> "Perfil Consulta: si sólo quieres visualizar tus datos de consumo y potencia. Perfil Avanzado: Si,
> además, necesitas descargarte tus datos y tener acceso al resto de funcionalidades del Área
> Clientes."

También existe una función de **descarga masiva multicontrato** documentada por i-DE: la propia
empresa ofrece descargar todos los datos de todos los contratos del titular. Es un indicio fuerte de
que el titular puede extraer sus datos en bloque; no es una autorización de acceso automatizado.

Del aviso legal `[índice, sin verificar en origen]` (`https://www.i-de.es/.../avisoLegal`, última
revisión 25-11-2025), dos cláusulas genéricas con lectura directa para este proyecto:

> "El USUARIO será el único y exclusivo responsable del uso de credenciales que afecten al acceso o
> registro en el sitio comprometiéndose a hacer un uso diligente y confidencial de aquellas."

> "Hacer propia la información, servicios, programas o datos (en adelante, "los Contenidos")
> pertenecientes a i-DE o a sus licenciantes." *(enumerado entre los usos prohibidos)*

**Lo que no se observó:** ninguna cláusula sobre medios automatizados, robots, scraping ni límites de
peticiones en el aviso legal completo indexado. El aviso legal es el boilerplate habitual de un sitio
corporativo: habla de "Contenidos" del sitio, no de las curvas de carga del titular.

**Preguntas abiertas para la firma:**
- ¿"Los Contenidos pertenecientes a i-DE" cubre la curva de carga del titular, o solo el sitio?
- ¿Hay condiciones específicas del Área Clientes o de la app (no solo el aviso legal) que prohíban la
  automatización?
- ¿El perfil Avanzado tiene condiciones de uso adicionales al activarlo?

### 3.3 Iberdrola Clientes (comercializadora)

Citas `[índice, sin verificar en origen]` (`https://www.iberdrola.es/informacion/informacion-legal`):

> "El USUARIO está expresamente autorizado para visualizar toda la información contenida en el sitio
> web, así como para efectuar reproducciones privadas de la misma en sus sistemas informáticos,
> siempre y cuando dichos contenidos sean para su uso exclusivo y no sean posteriormente cedidos a
> terceros."

`robots.txt` observado: `User-agent: *` / `Allow: /`, con exclusiones de rutas técnicas
(`*/c/portal/`, `/-/`, `*.pdf$`) y **sin** exclusión del área de datos de cliente.

La única cláusula anti-scraping encontrada pertenece a otro producto, las **Condiciones de Uso
Aceptable de la App de Movilidad Eléctrica**:

> "No crear ni acceder a cuentas para los servicios a través de medios no autorizados, como 'web
> scraping' o la creación de cuentas múltiples."

**Lo que no se observó:** ni una cláusula equivalente para el Área Cliente de suministro, ni mención
de RGPD/portabilidad en las páginas de información legal revisadas, ni un documento de condiciones de
la app de clientes de electricidad.

**Preguntas abiertas para la firma:**
- ¿Existen condiciones específicas del Área Cliente (electricidad) distintas del aviso legal general?
- ¿Se permite el acceso por API no documentada de la app, o el acceso debe quedarse en la web?
- El aviso legal permite "reproducciones privadas para uso exclusivo": ¿cubre un cliente propio de
  solo lectura?

### 3.4 Marco legal que hay que verificar (no verificado)

Un explorador apuntó a que la base legal del derecho del consumidor a obtener sus curvas de carga está
en la Ley 24/2013 del Sector Eléctrico, pero **no se citó el artículo verbatim**: el consolidado del
BOE se descargó y la búsqueda interna no localizó la expresión exacta. **No se afirma nada sobre su
contenido en este documento.** Si la firma quiere apoyarse en él, el paso es leer el consolidado del
BOE (`https://www.boe.es/eli/es/l/2013/12/26/24/con`) y citar el artículo con su texto.

## 4. Lo que el diseño ya hace para reducir el riesgo

No sustituye a la firma; explica por qué el riesgo se consideró acotado al plantear el proyecto:

- **Solo lectura** frente a las tres fuentes (P-02): ningún comando ni herramienta MCP cambia nada.
- **Cortesía** (P-03, §2.4 del arranque): caché agresiva, intervalos mínimos, parada ante `429`, `403`
  o captcha, `User-Agent` honesto. Nunca se resuelve un captcha ni se automatiza un segundo factor.
- **Credenciales** solo en el llavero del sistema (P-06); nunca en config, logs, errores, fixtures ni
  MCP. No hay herramienta de login en el MCP.
- **Datos del titular** que no salen de su máquina salvo hacia la propia fuente y sus sinks (P-07);
  CUPS enmascarado por defecto; avisos sin CUPS, dirección ni titular.
- **Sin re-identificación**: el proyecto no procesa datos de otras personas; cada instancia lee la
  cuenta de quien la ejecuta.
- **Sin uso comercial** del dato ni redistribución: no hay servidor, ni API pública, ni agregación
  entre usuarios.
- **Aviso de no afiliación** y ausencia de logos y colores corporativos (§2.6).

## 5. Decisión por fuente

Rellenar, firmar y fechar. Sin esta tabla completa no hay código de acceso.

| Fuente | Decisión | Condiciones que impone la firma | Fecha | Firma |
|---|---|---|---|---|
| Datadis | ☐ go ☐ no-go | | | |
| i-DE | ☐ go ☐ no-go | | | |
| Iberdrola Clientes | ☐ go ☐ no-go | | | |

**Qué pasa si una fuente sale no-go:** esa fuente queda fuera del proyecto (`src/<fuente>` no se
escribe, su cliente no se registra, el comando devuelve un error honesto de fuente no soportada). Si
salen no-go las tres, el proyecto se detiene y este repositorio queda como documento de diseño. Si
sale no-go una y go otra, el producto se limita a lo que quede autorizado y el README lo dice.

## 6. Cómo cerrar la puerta

1. Abrir en un navegador, con sesión no iniciada, estas URL y guardar el texto:
   - `https://datadis.es/aviso-legal` (y su versión en español de términos de uso)
   - `https://www.i-de.es/` → aviso legal y condiciones del Área Clientes
   - `https://www.iberdrola.es/informacion/informacion-legal` y las condiciones del Área Cliente
2. Pegar aquí los fragmentos que hablen de acceso automatizado, credenciales, propiedad del dato y
   límites, sustituyendo o confirmando las citas de la sección 3 (y quitando la marca "sin verificar
   en origen" de lo que se confirme).
3. Leer las preguntas abiertas de cada ficha y responderlas por escrito.
4. Firmar la tabla de la sección 5.
5. Solo entonces: H-04 (cuentas) y los spikes SPIKE-01 a SPIKE-04.
