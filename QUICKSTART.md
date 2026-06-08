# 🚀 Quick Start Guide - Pluralsight Report Generator GUI

## Para Mac 🍎

### 1. Instalar Go (si no lo tienes)
```bash
brew install go
```

### 2. Compilar la aplicación
```bash
cd /Users/angel.cruz@digitalfemsa.com/Workspace/Pluralsight
./build.sh
```

### 3. Ejecutar
```bash
./PluralsightReportGenerator
```

---

## Para Windows 🪟

### 1. Instalar Go (si no lo tienes)
- Descargar desde: https://go.dev/dl/
- Instalar MinGW-w64 desde: https://www.mingw-w64.org/downloads/

### 2. Compilar la aplicación
```cmd
cd C:\ruta\a\Pluralsight
build.bat
```

### 3. Ejecutar
- Doble clic en `PluralsightReportGenerator.exe`
- O desde cmd: `PluralsightReportGenerator.exe`

---

## 📝 Uso de la Aplicación

1. **Ingresa tu API Key de Pluralsight**
   - El campo está enmascarado para seguridad

2. **Selecciona los reportes que deseas generar**
   - ✅ Reporte HTML (prellenado)
   - ✅ Reporte CSV (prellenado)

3. **Haz clic en "Generar Reporte"**
   - Verás el progreso en tiempo real
   - Los reportes se guardarán en la carpeta `reports/`

---

## 📊 Archivos Generados

Los reportes se guardan con timestamp:
- `reports/pluralsight_report_YYYYMMDD_HHMMSS.html`
- `reports/pluralsight_report_YYYYMMDD_HHMMSS.csv`

---

## ❓ Problemas Comunes

### "command not found: go"
→ Instala Go y reinicia tu terminal

### Error al compilar
→ Ejecuta: `go mod tidy` y vuelve a compilar

### API Key inválida
→ Verifica que tu API Key sea correcta y tenga permisos

---

## 📚 Documentación Completa

Para más detalles, consulta `README_GUI.md`
