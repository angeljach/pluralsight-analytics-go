# 📚 Índice de Documentación - Pluralsight Report Generator

## 🎯 Inicio Rápido

¿Primera vez usando la aplicación? Empieza aquí:

1. **[QUICKSTART.md](QUICKSTART.md)** ⚡
   - Guía rápida de instalación y uso
   - Instrucciones para Mac y Windows
   - Pasos básicos en 3 minutos

## 📖 Documentación Principal

### Para Usuarios de la GUI

2. **[README_GUI.md](README_GUI.md)** 📱
   - Documentación completa de la versión GUI
   - Requisitos previos detallados
   - Instalación paso a paso
   - Compilación para diferentes plataformas
   - Solución de problemas

3. **[GUI_FEATURES.md](GUI_FEATURES.md)** ✨
   - Características detalladas de la interfaz
   - Descripción de cada elemento
   - Flujo de trabajo
   - Notificaciones y diálogos
   - Diseño visual

4. **[GUI_MOCKUP.txt](GUI_MOCKUP.txt)** 🎨
   - Mockup visual ASCII de la interfaz
   - Estados de la aplicación
   - Interacciones del usuario
   - Mensajes y diálogos

### Para Usuarios del CLI

5. **[README.md](README.md)** 💻
   - Documentación del proyecto completo
   - Incluye información de CLI y GUI
   - Requisitos y dependencias
   - Uso de la versión de línea de comandos

### Comparación y Decisión

6. **[CLI_vs_GUI.md](CLI_vs_GUI.md)** ⚖️
   - Comparación detallada entre versiones
   - Tabla comparativa de características
   - Cuándo usar cada versión
   - Casos de uso reales
   - Recomendaciones por tipo de usuario

## 📋 Resumen de Cambios

7. **[RESUMEN_CAMBIOS.md](RESUMEN_CAMBIOS.md)** ✅
   - Resumen de la implementación
   - Lista de archivos creados
   - Checklist de requisitos completados
   - Instrucciones de uso
   - Notas técnicas

## 🗂️ Estructura del Proyecto

```
Pluralsight/
├── 📱 APLICACIÓN GUI
│   ├── main_gui.go              # Código fuente de la GUI
│   ├── build.sh                 # Script de compilación (Mac/Linux)
│   └── build.bat                # Script de compilación (Windows)
│
├── 💻 APLICACIÓN CLI
│   └── main.go                  # Código fuente del CLI original
│
├── 📚 DOCUMENTACIÓN
│   ├── INDEX.md                 # Este archivo (índice)
│   ├── README.md                # README principal
│   ├── README_GUI.md            # Documentación GUI completa
│   ├── QUICKSTART.md            # Guía rápida
│   ├── GUI_FEATURES.md          # Características de la GUI
│   ├── GUI_MOCKUP.txt           # Mockup visual
│   ├── CLI_vs_GUI.md            # Comparación de versiones
│   └── RESUMEN_CAMBIOS.md       # Resumen de implementación
│
├── ⚙️ CONFIGURACIÓN
│   ├── go.mod                   # Dependencias de Go
│   ├── go.sum                   # Checksums de dependencias
│   ├── .env                     # Variables de entorno (CLI)
│   └── .gitignore               # Archivos ignorados por Git
│
└── 📊 REPORTES
    └── reports/                 # Carpeta de reportes generados
        ├── *.csv                # Reportes CSV
        └── *.html               # Reportes HTML
```

## 🎯 Guía de Lectura por Perfil

### 👤 Usuario Final (No Técnico)

**Lee en este orden:**
1. [QUICKSTART.md](QUICKSTART.md) - Para empezar rápido
2. [GUI_FEATURES.md](GUI_FEATURES.md) - Para entender la interfaz
3. [README_GUI.md](README_GUI.md) - Si tienes problemas

**Archivos que puedes ignorar:**
- CLI_vs_GUI.md (a menos que tengas curiosidad)
- RESUMEN_CAMBIOS.md (documentación técnica)
- main.go y main_gui.go (código fuente)

### 👨‍💻 Desarrollador / Usuario Técnico

**Lee en este orden:**
1. [README.md](README.md) - Visión general del proyecto
2. [CLI_vs_GUI.md](CLI_vs_GUI.md) - Para elegir versión
3. [RESUMEN_CAMBIOS.md](RESUMEN_CAMBIOS.md) - Detalles técnicos
4. [README_GUI.md](README_GUI.md) - Si usarás la GUI

**Archivos de interés:**
- main.go - Código CLI
- main_gui.go - Código GUI
- build.sh / build.bat - Scripts de compilación

### 🏢 Gerente / Tomador de Decisiones

**Lee en este orden:**
1. [CLI_vs_GUI.md](CLI_vs_GUI.md) - Para entender opciones
2. [GUI_FEATURES.md](GUI_FEATURES.md) - Características de la GUI
3. [README.md](README.md) - Visión general

**Enfócate en:**
- Tabla comparativa en CLI_vs_GUI.md
- Casos de uso reales
- Recomendaciones por tipo de usuario

## 🔍 Búsqueda Rápida

### ¿Cómo instalo la aplicación?
→ [QUICKSTART.md](QUICKSTART.md) - Sección "Instalar Go"

### ¿Cómo compilo la aplicación?
→ [QUICKSTART.md](QUICKSTART.md) - Sección "Compilar la aplicación"
→ [README_GUI.md](README_GUI.md) - Sección "Compilación"

### ¿Cómo uso la aplicación?
→ [QUICKSTART.md](QUICKSTART.md) - Sección "Uso de la Aplicación"
→ [GUI_FEATURES.md](GUI_FEATURES.md) - Sección "Flujo de Trabajo"

### ¿Qué hace cada botón/campo?
→ [GUI_FEATURES.md](GUI_FEATURES.md) - Sección "Interfaz de Usuario"
→ [GUI_MOCKUP.txt](GUI_MOCKUP.txt) - Mockups visuales

### ¿Qué reportes genera?
→ [README.md](README.md) - Sección "Output"
→ [RESUMEN_CAMBIOS.md](RESUMEN_CAMBIOS.md) - Sección "Reportes Generados"

### ¿Debo usar CLI o GUI?
→ [CLI_vs_GUI.md](CLI_vs_GUI.md) - Todo el documento

### ¿Cómo obtengo mi API Key?
→ [README_GUI.md](README_GUI.md) - Sección "Obtener API Key de Pluralsight"

### Tengo un error, ¿qué hago?
→ [README_GUI.md](README_GUI.md) - Sección "Solución de Problemas"
→ [QUICKSTART.md](QUICKSTART.md) - Sección "Problemas Comunes"

### ¿Qué cambios se hicieron?
→ [RESUMEN_CAMBIOS.md](RESUMEN_CAMBIOS.md) - Todo el documento

### ¿Cómo funciona la GUI internamente?
→ [RESUMEN_CAMBIOS.md](RESUMEN_CAMBIOS.md) - Sección "Notas Técnicas"
→ main_gui.go - Código fuente

## 📱 Archivos Ejecutables

Después de compilar, tendrás:

### Mac
```
PluralsightReportGenerator
```
- Ejecutar: `./PluralsightReportGenerator`
- O doble clic en Finder

### Windows
```
PluralsightReportGenerator.exe
```
- Ejecutar: `PluralsightReportGenerator.exe`
- O doble clic en Explorer

## 🛠️ Scripts de Compilación

### Mac/Linux
```bash
./build.sh
```
- Verifica Go
- Instala dependencias
- Compila la aplicación

### Windows
```cmd
build.bat
```
- Verifica Go
- Instala dependencias
- Compila la aplicación

## 📊 Tipos de Reportes

### CSV
- **Formato**: Valores separados por comas
- **Uso**: Excel, Google Sheets, análisis de datos
- **Contenido**: Datos tabulares de todas las evaluaciones

### HTML
- **Formato**: Página web interactiva
- **Uso**: Presentaciones, análisis visual, reportes ejecutivos
- **Contenido**: Dashboard con gráficos y filtros

## 🔗 Enlaces Útiles

- **Fyne Documentation**: https://developer.fyne.io/
- **Go Documentation**: https://go.dev/doc/
- **Pluralsight API**: https://developer.pluralsight.com/
- **MinGW-w64 (Windows)**: https://www.mingw-w64.org/downloads/

## 📞 Soporte

Si tienes preguntas o problemas:

1. **Revisa la documentación** en el orden sugerido arriba
2. **Consulta la sección de solución de problemas** en README_GUI.md
3. **Verifica los requisitos previos** en README_GUI.md
4. **Revisa los ejemplos** en CLI_vs_GUI.md

## ✅ Checklist de Inicio

Antes de empezar, asegúrate de tener:

- [ ] Go instalado (1.21 o superior)
- [ ] API Key de Pluralsight
- [ ] Xcode Command Line Tools (Mac) o MinGW-w64 (Windows)
- [ ] Permisos de escritura en la carpeta del proyecto

## 🎉 ¡Listo para Empezar!

Ahora que conoces la estructura de la documentación, te recomendamos:

1. **Si eres nuevo**: Empieza con [QUICKSTART.md](QUICKSTART.md)
2. **Si quieres detalles**: Lee [README_GUI.md](README_GUI.md)
3. **Si tienes dudas**: Consulta [CLI_vs_GUI.md](CLI_vs_GUI.md)

**¡Buena suerte con tus reportes de Pluralsight!** 🚀
