# Rescate Media

**Prototipo experimental en desarrollo, versión 0.4.**  
Desarrollado por **Súmarbyte**.

Rescate Media explora una forma sencilla de recuperar fotos de tarjetas SD y memorias extraíbles. Está pensado para fotógrafos y videógrafos. El código es original y no depende de TestDisk ni de PhotoRec. Funciona localmente y la interfaz está disponible en español, inglés y chino simplificado.

## Estado actual

- Con una imagen de disco de prueba, el programa puede detectar archivos JPEG contiguos y exportarlos. Se incluyen una demostración con dos fotos sintéticas y pruebas automatizadas.
- La versión de Windows incluye selección de unidades extraíbles, escaneo en modo de solo lectura y guardado en otro disco físico. **La lectura directa de SD todavía no es fiable:** el flujo pasó pruebas simuladas, pero no funcionó en la primera prueba con una SD física en Windows. No está lista para recuperar material irremplazable.
- RAW, video, audio, particiones y reparación son módulos previstos, no funciones terminadas. No se garantiza recuperar archivos fragmentados o sobrescritos. El escaneo también puede encontrar fotos que siguen presentes en la tarjeta.

## Ejecutar desde el código

1. Descarga o clona este repositorio e instala Go 1.24 o posterior.
2. En la carpeta del proyecto, ejecuta `go test ./...` para correr las pruebas.
3. Ejecuta `go run .`. El programa abre la interfaz en un navegador local.
4. Para una primera prueba, entra en **Recuperar archivos → Fotos → Probar con una imagen de disco → Probar con archivo de ejemplo**. Debería encontrar dos JPEG.
5. Para compilar en Windows, ejecuta `go build -o Rescate_Media.exe .`. Si vas a probar la lectura física, usa una **SD de descarte** y abre el ejecutable como administrador. La lista solo muestra las unidades que Windows identifica como extraíbles. No guardes archivos en el disco de origen.

## Contribuir

Puedes descargar el código con **Code → Download ZIP**, crear un *fork* y proponer cambios mediante un *pull request*. Son especialmente útiles las pruebas reproducibles de detección de lectores y tarjetas en Windows. Al reportar un fallo, incluye la versión de Windows, el modelo del lector, cómo aparece la unidad y el mensaje exacto. **No compartas fotos privadas ni imágenes de tus discos.** Usa archivos sintéticos o material que tengas permiso de publicar.

El código se distribuye bajo la [licencia MIT](LICENSE).
