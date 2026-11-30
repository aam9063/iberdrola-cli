# Puerta legal (H-03)

> **ESTADO: FIRMADA POR EL PROPIETARIO EL 2026-11-30.**
> Datadis: go condicionado · i-DE: go condicionado · Iberdrola Clientes: go con **riesgo asumido**.
> Las condiciones de cada fila son vinculantes y sobreviven a la firma: dos de ellas siguen sin
> cumplirse porque exigen entrar en las cuentas del titular (sección 6, pasos 2 y 3), y mientras no
> se cumplan esa fuente no se toca. La v1 cubre las tres fuentes: consumo, potencia, contador, ICP y
> facturas.
> Lo que sigue son hechos observados y decisiones del propietario, no un dictamen jurídico.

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

## 2. Método y alcance de esta revisión

**Hecho observado el 2026-11-30.** Desde el entorno de los agentes los tres dominios rechazaban la
descarga (HTTP 403 en `datadis.es` e `iberdrola.es`, 503 en `i-de.es`). La versión anterior de este
documento dependía por eso de citas de segunda mano, indexadas por un buscador.

Esta versión sustituye todas esas citas. Se abrieron las páginas en el navegador Chrome del propietario
(un navegador normal no recibe esos errores) y se leyó el texto vigente. Cada cita lleva su URL y la
sección donde está. Se marca como **[leído en origen]** lo que se vio en la página oficial el
2026-11-30 y como **[no verificable]** lo que sigue fuera de alcance.

**Fuera de alcance, y por qué:**

- **Documentación y condiciones de la API de Datadis.** La URL oficial (`https://datadis.es/private-api`)
  redirige a la pantalla de inicio de sesión. Un agente no inicia sesión con credenciales del
  propietario. Queda como condición de la firma (sección 5).
- **Condiciones de la App Iberdrola Clientes.** Se aceptan dentro de la app al registrarse; no se
  encontraron publicadas en abierto.
- **Condiciones que i-DE muestre dentro de su Área Clientes** tras iniciar sesión.

**Sobre las citas.** Se transcriben fragmentos cortos; para el resto se resume y se da la sección. Las
páginas cambian: antes de firmar conviene comprobar que la fecha de "última revisión" sigue siendo la
anotada.

## 3. Ficha por fuente

### 3.1 Datadis (Plataforma Datadis C.B.)

**Qué es.** Plataforma creada por las distribuidoras para que el titular consulte sus datos y autorice
a terceros a acceder a ellos. Responsable de los datos de usuario: Plataforma Datadis C.B. (Madrid).
Responsables de los datos de suministro: las propias distribuidoras. **[leído en origen]**

**Qué dicen sus textos** (`https://datadis.es/terms-of-use` y `https://datadis.es/legal-notice`, en
español; las dos páginas tienen el mismo contenido en el bloque de datos de suministro):

- Propósito: la plataforma permite al consumidor consultar, en una sola ventana, la información
  desagregada, actual e histórica, de todos sus contratos de los que es titular, y autorizar a
  terceros el acceso a ella.
- Quién accede: los datos serán "accesibles por Ud. o por las personas a las que expresamente
  autorice", y cada acceso de un tercero autorizado se vuelve a pedir al titular.
- Base jurídica declarada: la plataforma existe para facilitar que las distribuidoras cumplan su
  **obligación legal** de dar al titular información completa y actualizada de su consumo.
- Qué datos incluye: NIF, CUPS, tarifa de acceso, potencia contratada, máxima potencia demandada y
  curvas de carga horaria, entre otros.
- Conservación: la plataforma no almacena los datos de consumo salvo descargas de varios suministros
  (cifrado, máximo 72 horas).
- Derechos (acceso, portabilidad, etc.) sobre esos datos: se ejercen ante la distribuidora.

**Lo que no hay** en las tres páginas legales vigentes (términos, aviso legal, privacidad, en español e
inglés), tras buscar "automatiz", "robot", "scrap", "límite" y "credencial": ninguna cláusula sobre
medios automatizados, límite de peticiones ni compartición de credenciales. `datadis.es/robots.txt`
devuelve 404 (no existe).

**Dato nuevo respecto a la versión anterior.** La cita sobre "usar la información exclusivamente para
los fines de la plataforma y no re-identificar" **no aparece** en ninguna página vigente. Venía de una
copia indexada, probablemente de otra versión del texto. Lo único vigente parecido es una frase que
dice que la información **agregada** pública no permite re-identificar a los titulares. Se descarta
como obligación; el diseño la cumple igualmente (sección 4).

**Respuestas a las preguntas abiertas**

1. *¿El uso de la API con usuario y contraseña del titular desde un binario local encaja en "usted o
   las personas que autorice"?* **Sí en cuanto a quién accede**: el que accede es el propio titular,
   con sus credenciales, desde su máquina; el binario es una herramienta suya, no un tercero. La
   cuestión de si la API tiene condiciones propias **no se puede responder** desde fuera (está tras el
   login). Se convierte en condición de la firma: el propietario lee las condiciones de la API en su
   área privada antes de SPIKE-01 y deja anotada la fecha aquí.
2. *¿Cómo se leen "exclusivamente para los fines de la plataforma" y la no re-identificación para un
   uso estrictamente personal?* **No son texto vigente** (ver arriba). Aun así el proyecto respeta su
   espíritu: cada instancia lee solo la cuenta de quien la ejecuta, no procesa datos de otras personas,
   no agrega ni redistribuye. Si las condiciones de la API del área privada las incluyen, mandan ellas.
3. *¿Existe límite de peticiones documentado o "API pública" que marcar en la cuenta?* **No hay límite
   publicado en abierto.** La documentación de la API está tras el login. Se asume que existe y se
   aplica cortesía por defecto (sección 4); el propietario anota aquí el límite real si lo ve.
   Además, la propia página pública de consultas (`https://datadis.es/queries`) remite a la API
   para rangos de fechas más amplios, lo que confirma que la API es el canal previsto para ese uso
   **[leído en origen]**.

### 3.2 i-DE (distribuidora)

**Qué es.** Distribuidora del grupo Iberdrola: actividad regulada por la Ley 24/2013 (lo dice su
propio aviso legal). Su Área Clientes tiene **perfil Consulta** (ver consumo y potencia) y **perfil
Avanzado** (descargar datos y resto de funciones). **[leído en origen]**

**Aviso legal vigente** (`https://www.i-de.es/informacion-legal`, "Última revisión: 25 de noviembre de
2025") **[leído en origen]**:

- Credenciales: el usuario es "único y exclusivo responsable del uso de credenciales" y se compromete a
  usarlas de forma diligente y confidencial.
- Usos prohibidos (enumerados): actividades ilícitas, contenidos racistas o similares, dañar sistemas de
  i-DE o de terceros, acceder a cuentas de otros usuarios, y usar el sitio o su información **con fines
  comerciales, políticos o publicitarios**.
- Propiedad intelectual: i-DE reserva los derechos sobre el diseño, textos, software, marcas y demás
  contenidos del sitio y prohíbe reproducirlos o distribuirlos con fines comerciales sin autorización.
- Derecho de exclusión (sección 8): puede denegar o retirar el acceso, con causa justificada, a quien
  incumpla el aviso.
- La sección 2 dice además que lo dispuesto se entiende "sin perjuicio de las condiciones especiales"
  que apliquen a quien tenga una posición con condiciones particulares.

**Lo que no hay** en el aviso legal: ninguna cláusula sobre robots, scraping, medios automatizados ni
límite de peticiones.

**Dato nuevo respecto a la versión anterior.** La frase "hacer propia la información, servicios,
programas o datos pertenecientes a i-DE" **no figura** en el aviso vigente (revisión de 25-11-2025).
La cita anterior venía de una copia indexada de otra versión. Lo que sí hay es la prohibición de uso
comercial descrita arriba.

**`robots.txt`** (`https://www.i-de.es/robots.txt`) **[leído en origen]**: `User-agent: *`, `Allow: /`,
y solo excluye `/consumidores/inicio.html/`, una página de novedades y dos patrones de filtro por
provincia y municipio. **No excluye** `/consumidores/rest/`, la ruta que usan python-oligo e ideenergy.
Dato a respetar: no se toca `/consumidores/inicio.html/`.

**Descarga de datos por el propio titular.** El manual oficial de alta
(`https://www.i-de.es/documents/d/guest/manual_usuario_cliente`) dice que el perfil Avanzado es el que
permite descargar los datos, y el manual de descarga multicontrato
(`https://www.i-de.es/socdis/gc/prod/es_ES/contenidos/docs/Manual_Descargas_Multicontrato.pdf`) dice
que se pueden bajar los datos de todos los contratos, incluidos los de terceros que el usuario
gestiona. Es un indicio fuerte de que el titular puede extraer sus datos; **no es una autorización
de acceso automatizado**. **[leído en origen]**

**Respuestas a las preguntas abiertas**

1. *¿"Los Contenidos pertenecientes a i-DE" cubre la curva de carga del titular, o solo el sitio?*
   **Solo el sitio, y la frase ya no existe** en el aviso vigente. La reserva de propiedad
   intelectual enumera diseño, imágenes, textos, software y marcas, y su prohibición se limita a
   reproducciones **con fines comerciales**. La curva de carga es un dato del titular que la Ley
   24/2013 reconoce como suyo (sección 3.4). El riesgo real que queda es el **uso comercial**, que sí
   está prohibido: de ahí la condición de no comercialización.
2. *¿Hay condiciones específicas del Área Clientes o de la app, además del aviso legal, que prohíban
   la automatización?* **No se ha encontrado ninguna.** Al registrarse, el usuario marca que ha leído
   las "condiciones de uso" (manual de alta, p. 7), y no hay otro documento de condiciones en los
   manuales ni en las páginas legales. **No se puede probar la ausencia** de textos que solo se vean
   dentro de la sesión: condición de la firma, el propietario revisa lo que aceptó al darse de alta.
3. *¿El perfil Avanzado tiene condiciones de uso adicionales al activarlo?* **No según el manual
   oficial** (pp. 11 a 13): cambiar de perfil consiste en subir una copia del documento de identidad
   y continuar, y el motivo que da es la seguridad, porque el perfil da acceso a más datos. No se
   menciona ninguna condición nueva que aceptar.
   Consecuencia práctica: **el perfil Avanzado exige copia del DNI/NIE** (H-04).

### 3.3 Iberdrola Clientes (comercializadora)

**Aviso legal** (`https://www.iberdrola.es/informacion/informacion-legal`, Iberdrola Clientes, S.A.U.)
**[leído en origen]**:

- Permite al usuario ver toda la información del sitio web y hacer "reproducciones privadas de la
  misma en sus sistemas informáticos" para uso exclusivo y sin cederla después a terceros.
- Reserva los derechos de propiedad intelectual e industrial sobre contenidos, diseño y código, y
  prohíbe la reproducción, distribución o transformación no autorizada.
- Dice que se aplican, además, las condiciones particulares de los servicios que el usuario
  contrate. No hay cláusula sobre robots ni medios automatizados.

**`robots.txt`** (`https://www.iberdrola.es/robots.txt`) **[leído en origen]**: `Allow: /`, con
exclusiones de rutas técnicas (`*/c/portal/`, `/-/`, `/webclipb/`, carrito de contratación) y de
ficheros `*.pdf`, `*.doc`, `*.docx`. Permite expresamente `/wclifral/login`. **Ojo con los PDF:** el
`robots.txt` excluye `*.pdf`, y las facturas son PDF.

**Condiciones de la App.** Un documento oficial del programa Mi Iberdrola
(`https://www.iberdrola.es/documents/20122/19776235/cond_gen_miiberdrola_es.pdf`) confirma que **existen
condiciones generales de uso de la App Iberdrola Clientes, que se aceptan al registrarse en ella**. No
están publicadas en las páginas legales abiertas. La única cláusula anti-scraping hallada pertenece a
otro producto (app de movilidad eléctrica) y no aplica al suministro.

**Respuestas a las preguntas abiertas**

1. *¿Existen condiciones específicas del Área Cliente (electricidad) distintas del aviso legal
   general?* **Sí existen para la App Iberdrola Clientes y no son públicas.** No se pueden leer
   desde fuera. Mientras no se lean, no se puede afirmar que permitan o prohíban el acceso
   automatizado.
2. *¿Se permite el acceso por API no documentada de la app, o debe quedarse en la web?*
   **Ningún documento lo autoriza.** La API de la app no está documentada y sus endpoints siguen sin
   confirmar (spikes del arranque). No hay base documental, y de las tres fuentes es la de menos valor
   propio: el consumo ya lo cubren Datadis e i-DE y solo aportaría facturas.
3. *El aviso legal permite "reproducciones privadas para uso exclusivo": ¿cubre un cliente propio de
   solo lectura?* **Cubre guardar para uso propio lo que el titular ve en el sitio, y exige no
   cederlo a terceros.** No dice nada sobre el medio de acceso. El diseño ya respeta la parte que sí
   dice (sin servidor, sin cesión, P-07), pero no basta para autorizar un acceso automatizado a un
   área con condiciones no leídas.

### 3.4 Marco legal (verificado en el BOE)

**[leído en origen]** Ley 24/2013, de 26 de diciembre, del Sector Eléctrico, texto consolidado:
`https://www.boe.es/buscar/act.php?id=BOE-A-2013-13645`.

**Artículo 44.1.m).** Entre los derechos del consumidor en relación con el suministro figura "tener a
su disposición sus datos de consumo", y poder, mediante **acuerdo explícito y gratuito**, dar acceso a
los datos de medidas a los sujetos que corresponda, sin que se le puedan facturar costes por ello.

**Artículo 44.1.n).** El consumidor tiene derecho a estar informado de su consumo real de electricidad
y de los costes correspondientes, sin coste adicional.

**Qué se deduce y qué no.**

- Sí: el dato de consumo es **del titular**, y la ley le reconoce el derecho a disponer de él
  gratuitamente. Eso apoya que acceder a sus propios datos no es un uso ilegítimo del dato.
- No: la ley reconoce el derecho al **dato**, no a un canal técnico concreto. Qué canal se puede usar
  (web, app, API, cliente automatizado) lo deciden las condiciones de cada plataforma. Por eso esta
  puerta sigue siendo necesaria aunque la ley esté de nuestro lado.
- La resolución de la AEPD que se revisó (`https://www.aepd.es/documento/ai-00058-2024.pdf`) trata un
  caso de acceso a datos de consumo ante i-DE desde el derecho de acceso del RGPD (art. 15) y no cita
  la Ley 24/2013. **No se usa como base** de nada en este documento.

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

Decisión tomada el 2026-11-30 y firmada por el propietario el mismo día. Las condiciones de la
columna central son vinculantes: no son recomendaciones.

| Fuente | Decisión | Condiciones que impone la firma | Fecha | Firma |
|---|---|---|---|---|
| Datadis | ☒ go (condicionado) ☐ no-go | 1. Solo la cuenta del propio titular, solo lectura, sin gestionar autorizaciones de terceros. 2. **Antes de SPIKE-01**, el propietario lee las condiciones y límites de la API en su área privada (tras iniciar sesión) y anota aquí fecha y resultado; si prohíben el uso automatizado o fijan un límite, se respeta o la decisión pasa a no-go. 3. Cortesía por defecto: intervalo mínimo, caché, parada ante `429`/`403`/captcha. 4. Sin servidor, sin cesión ni agregación de datos. | 2026-11-30 | **firmado: Albert · 2026-11-30** (condiciones pendientes: nº 2) |
| i-DE | ☒ go (condicionado) ☐ no-go | 1. Solo la cuenta del propio titular con perfil Avanzado, solo lectura. 2. **Sin ningún uso comercial** (el aviso legal lo prohíbe): proyecto abierto sin servicio alojado, sin venta ni suscripción. 3. Los endpoints no están documentados: pueden cambiar o cerrarse; la CLI degrada con un error honesto, nunca reintenta en bucle. 4. Parar ante `429`, `403`, captcha o segundo factor; no eludirlos nunca. 5. Respetar `robots.txt` (no tocar `/consumidores/inicio.html/`) y `User-Agent` honesto. 6. Datadis es la fuente preferente: i-DE solo para lo que Datadis no da (contador, ICP). 7. El propietario revisa lo que aceptó al registrarse en el Área Clientes y anota aquí fecha y resultado; si hay una prohibición expresa de automatización, pasa a no-go. 8. Se asume el riesgo de que i-DE ejerza su derecho de exclusión (suspender la cuenta del titular). | 2026-11-30 | **firmado: Albert · 2026-11-30** (condiciones pendientes: nº 7) |
| Iberdrola Clientes | ☒ go (riesgo asumido) ☐ no-go | 1. **No hay condiciones publicadas del área de cliente ni de la App**: se aceptaron al registrarse y no son consultables sin entrar. No existe permiso escrito al que apuntar; lo que hay es una decisión consciente del propietario de asumir el riesgo (véase el registro de cambios). 2. Solo la cuenta del propio titular, solo lectura: **la v1 no escribe nada en la cuenta** ni presenta reclamaciones. 3. Sin uso comercial. 4. Parar ante `429`, `403`, captcha o segundo factor; no eludirlos nunca. 5. `bill download` escribe solo en el directorio que indique el usuario y nunca sobrescribe sin `--yes`. 6. Sin herramienta MCP que escriba ni de descarga: las facturas por MCP son de lectura y con el mismo JSON que `--json`. 7. Se asume el riesgo de que la comercializadora ejerza su derecho de exclusión. **Reapertura de las condiciones:** si el propietario llega a leer las condiciones de la App dentro de su cuenta, se anotan aquí con fecha y resultado, y esta fila pasa de «riesgo asumido» a «go condicionado» o a no-go. | 2026-11-30 | **firmado: Albert · 2026-11-30** (riesgo asumido; condición 1 no verificable) |

**Qué pasa si una fuente sale no-go:** esa fuente queda fuera del proyecto (`src/<fuente>` no se
escribe, su cliente no se registra, el comando devuelve un error honesto de fuente no soportada). Si
salen no-go las tres, el proyecto se detiene y este repositorio queda como documento de diseño. Si
sale no-go una y go otra, el producto se limita a lo que quede autorizado y el README lo dice.

**Efecto de la decisión propuesta en el diseño** (para aplicar cuando firmes):

- Iberdrola Clientes no-go: no se escribe `src/iberdrola` (SRC de facturas). `iberdrola bill` devuelve
  error de fuente no soportada y la herramienta MCP `facturas` no se registra. **Ya aplicado** en
  `iberdrola-cli-arranque.md` y `AGENTS.md` (2026-11-30): la fuente y todo lo que la toca figuran como
  reservados, y la decisión D-11 describe cómo reabrirla.
- Datadis e i-DE: el producto de la v1 es consumo, potencia, contador y estado del ICP, que salen
  de esas dos fuentes.

## 6. Estado de los pasos para cerrar la puerta

| # | Paso | Estado |
|---|---|---|
| 1 | Revisar la sección 3 y la tabla de la sección 5 | Hecho el 2026-11-30 |
| 2 | **Datadis, condición 2:** iniciar sesión en el área privada, leer las condiciones y los límites de la API y anotar aquí fecha y resultado | **PENDIENTE** — bloquea SPIKE-01 |
| 3 | **i-DE, condición 7:** comprobar en la cuenta qué condiciones se aceptaron al registrarse y anotar fecha y resultado | **PENDIENTE** — bloquea SPIKE-02 |
| 4 | Firmar la tabla de la sección 5 | Firmada el 2026-11-30 por el propietario |

Con la firma hecha se puede avanzar en H-04 (cuentas) y en los spikes, **solo contra fuentes firmadas**:
SPIKE-01 espera al paso 2, SPIKE-02 al paso 3, SPIKE-03 está reservado y SPIKE-04 (periodos 2.0TD) no
depende de esta puerta.

## 7. Registro de cambios de este documento

- **2026-11-30.** Las citas de segunda mano se sustituyen por texto leído en origen. Dos citas del
  borrador anterior **no existen en los textos vigentes** y se retiran: la de re-identificación de
  Datadis y la de "hacer propia la información" de i-DE. Se verifica el artículo 44.1.m) de la Ley
  24/2013 en el BOE. Se responden las nueve preguntas abiertas. Se rellena la tabla de la sección 5 con
  una propuesta.
- **2026-11-30.** **Firma del propietario:** Datadis go condicionado, i-DE go condicionado, Iberdrola
  Clientes no-go por ahora. Las condiciones 2 de Datadis y 7 de i-DE quedan pendientes y bloquean su
  spike respectivo.
- **2026-11-30.** **Reversión de Iberdrola Clientes por decisión del propietario: de no-go a go con
  riesgo asumido.** Motivo textual: «Asumo el riesgo y reabro facturas». Se apoya en el precedente de
  `vodafone-cli`, que lee las facturas de su operador contra la API privada de la web sin haber leído
  condiciones tampoco. Queda escrito que **no hay permiso**: hay una decisión con fecha, con nombre y
  con condiciones (solo lectura, sin uso comercial, parada ante bloqueo, nada de escrituras), que es
  justo lo que el antecedente no deja por escrito. Facturas vuelve a la v1: SPIKE-03, SRC-04 y CMD-03.

## 8. Cuenta de verificación (titular voluntario)

El propietario del repositorio no tiene suministro con estas empresas, así que la verificación contra
la fuente real se hace con la cuenta de un **titular voluntario** (ADR 0002). Sin la línea de abajo
rellenada, **H-04, los tres spikes y `make live` siguen bloqueados**.

Reglas, que no son negociables:

- Las credenciales no salen de la máquina del titular. No se piden por chat, correo ni fichero.
- La captura la ejecuta el titular en su equipo, o el desarrollador sentado delante de ella y con el
  titular presente.
- Lo que viaja al repositorio son capturas pasadas por `scripts/scrub-fixtures.sh` y aceptadas por el
  escaneo de `scripts/check.sh`. Nunca la cuenta, nunca el token, nunca un CUPS sin enmascarar.
- El consentimiento se puede revocar en cualquier momento: se dejan de usar las capturas y se borran
  los fixtures que dependían de esa cuenta.

| Titular voluntario | Qué autoriza | Fecha | Firma |
|---|---|---|---|
| *(pendiente)* | *(pendiente: Datadis / i-DE / Iberdrola Clientes, y si autoriza capturas de `make live`)* | | |
