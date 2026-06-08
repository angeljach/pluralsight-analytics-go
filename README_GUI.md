# Pluralsight Report Generator - GUI Version

Aplicación GUI multiplataforma para generar reportes de evaluaciones de habilidades de Pluralsight.

## 🎯 Características

- **Interfaz gráfica intuitiva** compatible con Mac y Windows
- **Campo de API Key enmascarado** para mayor seguridad
- **Checkboxes preseleccionados** para elegir tipos de reporte (HTML y CSV)
- **Barra de progreso** que muestra el estado de la generación
- **Reportes interactivos** con gráficos y análisis detallados

## 📋 Requisitos Previos

### Para Mac:
```bash
# Instalar Homebrew si no lo tienes
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Instalar Go
brew install go

# Instalar dependencias de Fyne para Mac
xcode-select --install
```

### Para Windows:
1. Descargar e instalar Go desde: https://go.dev/dl/
2. Instalar gcc (MinGW-w64): https://www.mingw-w64.org/downloads/
3. Agregar Go y gcc al PATH del sistema

## 🚀 Instalación

1. **Clonar o descargar el proyecto**

2. **Instalar dependencias de Go:**
```bash
cd /ruta/al/proyecto/Pluralsight
go mod download
go mod tidy
```

## 🏗️ Compilación

### Para Mac:
```bash
# Compilar la aplicación GUI
go build -o PluralsightReportGenerator main_gui.go

# Ejecutar
./PluralsightReportGenerator
```

### Para Windows:
```bash
# Compilar la aplicación GUI
go build -o PluralsightReportGenerator.exe main_gui.go

# Ejecutar
PluralsightReportGenerator.exe
```

### Compilación cruzada (opcional):

**Desde Mac para Windows:**
```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc go build -o PluralsightReportGenerator.exe main_gui.go
```

**Desde Windows para Mac:**
```bash
set GOOS=darwin
set GOARCH=amd64
set CGO_ENABLED=1
go build -o PluralsightReportGenerator main_gui.go
```

## 📱 Uso de la Aplicación

1. **Ejecutar la aplicación**
   - En Mac: Doble clic en `PluralsightReportGenerator` o ejecutar desde terminal
   - En Windows: Doble clic en `PluralsightReportGenerator.exe`

2. **Ingresar API Key**
   - Pega tu API Key de Pluralsight en el campo de texto
   - La API Key se mostrará enmascarada con asteriscos por seguridad

3. **Seleccionar tipos de reporte**
   - ✅ **Reporte HTML**: Genera un reporte interactivo con gráficos (prellenado)
   - ✅ **Reporte CSV**: Genera un archivo CSV con los datos (prellenado)
   - Puedes deseleccionar cualquiera si solo necesitas uno

4. **Generar Reporte**
   - Haz clic en el botón "Generar Reporte"
   - Verás una barra de progreso y mensajes de estado
   - Los reportes se guardarán en la carpeta `reports/`

## 📊 Tipos de Reporte

### Reporte HTML
- Dashboard interactivo con gráficos
- Filtros por fecha, skill y nivel
- Estadísticas en tiempo real
- Top 10 skills más evaluadas
- Distribución de niveles
- Usuarios más activos
- Tendencias temporales

### Reporte CSV
- Formato tabular para análisis en Excel
- Incluye todos los campos de evaluación
- Fácil de importar en otras herramientas

## 🔑 Obtener API Key de Pluralsight

1. Inicia sesión en tu cuenta de Pluralsight
2. Ve a la configuración de tu organización
3. Busca la sección de API Keys
4. Genera una nueva API Key o usa una existente
5. Copia la API Key completa

## 📁 Estructura de Archivos

```
Pluralsight/
├── main.go                    # Script CLI original
├── main_gui.go                # Aplicación GUI
├── go.mod                     # Dependencias
├── go.sum                     # Checksums de dependencias
├── README.md                  # README original
├── README_GUI.md              # Este archivo
└── reports/                   # Carpeta de reportes generados
    ├── pluralsight_report_YYYYMMDD_HHMMSS.html
    └── pluralsight_report_YYYYMMDD_HHMMSS.csv
```

## 🛠️ Solución de Problemas

### Error: "command not found: go"
- Asegúrate de que Go esté instalado y en tu PATH
- Reinicia tu terminal después de instalar Go

### Error al compilar en Mac: "xcrun: error"
- Ejecuta: `xcode-select --install`
- Acepta la instalación de las herramientas de línea de comandos

### Error al compilar en Windows: "gcc: command not found"
- Instala MinGW-w64 y agrégalo al PATH
- Reinicia tu terminal después de la instalación

### La aplicación no se abre en Mac
- Haz clic derecho → Abrir (la primera vez)
- O ejecuta: `chmod +x PluralsightReportGenerator`

### Error de API Key inválida
- Verifica que la API Key sea correcta
- Asegúrate de tener permisos para acceder a la API
- Verifica tu conexión a internet

## 🎨 Capturas de Pantalla

La aplicación incluye:
- 🔐 Campo de entrada de API Key (enmascarado)
- ☑️ Checkbox para Reporte HTML (marcado por defecto)
- ☑️ Checkbox para Reporte CSV (marcado por defecto)
- 🔘 Botón "Generar Reporte"
- 📊 Barra de progreso animada
- 📝 Mensajes de estado en tiempo real

## 📝 Notas Adicionales

- Los reportes se generan con timestamp para evitar sobrescribir archivos existentes
- La aplicación crea automáticamente la carpeta `reports/` si no existe
- El reporte HTML incluye gráficos interactivos con Chart.js
- La aplicación funciona de forma asíncrona para no bloquear la interfaz

## 🔄 Versión CLI Original

Si prefieres usar la versión de línea de comandos original:
```bash
# Configurar API Key
export PLURALSIGHT_API_KEY="tu-api-key-aqui"

# Ejecutar
go run main.go
```

## 📞 Soporte

Para problemas o preguntas:
1. Verifica la documentación de Fyne: https://developer.fyne.io/
2. Revisa los logs de error en la aplicación
3. Verifica que tu API Key tenga los permisos correctos

## 🚀 Próximas Mejoras

- [ ] Selector de carpeta de destino para reportes
- [ ] Filtros de fecha en la GUI
- [ ] Vista previa de datos antes de generar
- [ ] Soporte para múltiples cuentas de Pluralsight
- [ ] Exportación a PDF
- [ ] Programación de reportes automáticos

---

**Desarrollado con ❤️ usando Go y Fyne**
