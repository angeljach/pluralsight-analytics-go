# 🎨 Características de la GUI - Pluralsight Report Generator

## ✨ Interfaz de Usuario

### 🔐 Campo de API Key
- **Tipo**: Campo de contraseña (PasswordEntry)
- **Características**:
  - Texto enmascarado con asteriscos (****)
  - Placeholder: "Ingresa tu API Key de Pluralsight"
  - Validación: No permite generar reportes sin API Key

### ☑️ Checkbox: Reporte HTML
- **Estado inicial**: ✅ Marcado (true)
- **Función**: Genera reporte HTML interactivo con gráficos
- **Características del reporte**:
  - Dashboard con estadísticas
  - Gráficos interactivos (Chart.js)
  - Filtros por fecha, skill y nivel
  - Top 10 skills más evaluadas
  - Distribución de niveles
  - Usuarios más activos
  - Tendencias temporales
  - Tabla con primeros 100 resultados

### ☑️ Checkbox: Reporte CSV
- **Estado inicial**: ✅ Marcado (true)
- **Función**: Genera reporte CSV para análisis en Excel
- **Características del reporte**:
  - Formato tabular
  - Todos los campos de evaluación
  - Compatible con Excel, Google Sheets, etc.
  - Fácil de importar en herramientas de análisis

### 🔘 Botón "Generar Reporte"
- **Texto**: "Generar Reporte"
- **Comportamiento**:
  - Se deshabilita durante la generación
  - Valida que haya API Key
  - Valida que al menos un checkbox esté marcado
  - Ejecuta el proceso en segundo plano (goroutine)
  - Se rehabilita al terminar

### 📊 Barra de Progreso
- **Tipo**: ProgressBarInfinite (animación continua)
- **Comportamiento**:
  - Oculta por defecto
  - Se muestra durante la generación
  - Se oculta al terminar o en caso de error

### 📝 Etiqueta de Estado
- **Mensajes**:
  - Inicial: "Listo para generar reportes"
  - Durante: "Obteniendo datos de Pluralsight..."
  - Durante: "Fetched X skill assessment results. Total so far: Y"
  - Durante: "Generando reporte CSV..."
  - Durante: "Generando reporte HTML..."
  - Éxito: "✅ Reportes generados exitosamente! (X registros)"
  - Error: "Error: [mensaje de error]"

## 🎯 Flujo de Trabajo

```
1. Usuario abre la aplicación
   ↓
2. Ingresa API Key (enmascarada)
   ↓
3. Selecciona tipos de reporte (HTML y/o CSV)
   ↓
4. Hace clic en "Generar Reporte"
   ↓
5. Validaciones:
   - ¿API Key presente? → Si no, mostrar error
   - ¿Al menos un checkbox marcado? → Si no, mostrar error
   ↓
6. Botón se deshabilita
   ↓
7. Barra de progreso se muestra
   ↓
8. Proceso asíncrono:
   a. Obtener datos de Pluralsight API
   b. Actualizar estado con progreso
   c. Generar reportes seleccionados
   ↓
9. Ocultar barra de progreso
   ↓
10. Rehabilitar botón
    ↓
11. Mostrar diálogo de éxito con rutas de archivos
```

## 🎨 Diseño Visual

### Ventana Principal
- **Tamaño**: 600x400 píxeles
- **Título**: "Pluralsight Report Generator"
- **Layout**: Vertical (VBox) con padding

### Elementos (de arriba a abajo)
1. Label: "🔐 API Key de Pluralsight"
2. PasswordEntry (campo enmascarado)
3. Separator (línea divisoria)
4. Label: "📊 Tipos de Reporte"
5. Checkbox: "Reporte HTML" ✅
6. Checkbox: "Reporte CSV" ✅
7. Separator (línea divisoria)
8. Button: "Generar Reporte"
9. ProgressBar (oculta inicialmente)
10. Separator (línea divisoria)
11. Label: Estado actual

## 🔔 Notificaciones

### Diálogos de Error
- **API Key vacía**: "Por favor ingresa tu API Key"
- **Sin checkboxes**: "Selecciona al menos un tipo de reporte"
- **Error de API**: Muestra el mensaje de error específico
- **Error generando CSV**: "Error generando CSV: [detalle]"
- **Error generando HTML**: "Error generando HTML: [detalle]"

### Diálogo de Éxito
- **Título**: "Éxito"
- **Mensaje**: 
  ```
  Se generaron los siguientes reportes:
  
  📄 CSV: reports/pluralsight_report_YYYYMMDD_HHMMSS.csv
  📄 HTML: reports/pluralsight_report_YYYYMMDD_HHMMSS.html
  ```

### Diálogo de Información (sin resultados)
- **Título**: "Sin resultados"
- **Mensaje**: "No se encontraron evaluaciones de habilidades."

## 🔒 Seguridad

- **API Key enmascarada**: El texto se muestra como asteriscos
- **No se guarda en archivos**: La API Key solo existe en memoria
- **Validación antes de enviar**: Se verifica que la API Key no esté vacía

## 🌐 Compatibilidad

### Sistemas Operativos
- ✅ macOS (10.12+)
- ✅ Windows (7+)
- ✅ Linux (con X11 o Wayland)

### Arquitecturas
- ✅ AMD64 (x86_64)
- ✅ ARM64 (Apple Silicon)
- ✅ 386 (32-bit)

## 📦 Dependencias

- **Fyne v2.4.5**: Framework GUI multiplataforma
- **Go 1.21+**: Lenguaje de programación
- **godotenv**: Para cargar variables de entorno (opcional en GUI)

## 🎁 Ventajas sobre la versión CLI

1. **Más intuitiva**: No requiere conocimientos de terminal
2. **Visual**: Feedback en tiempo real con barra de progreso
3. **Segura**: API Key enmascarada
4. **Flexible**: Selección fácil de tipos de reporte
5. **Multiplataforma**: Mismo código para Mac y Windows
6. **Moderna**: Interfaz gráfica nativa
7. **Amigable**: Diálogos informativos y de error claros

## 🔮 Posibles Mejoras Futuras

- [ ] Selector de carpeta de destino
- [ ] Filtros de fecha en la GUI
- [ ] Vista previa de datos
- [ ] Múltiples cuentas
- [ ] Temas claro/oscuro
- [ ] Internacionalización (i18n)
- [ ] Historial de reportes generados
- [ ] Configuración persistente
- [ ] Exportación a PDF
- [ ] Programación de reportes automáticos
