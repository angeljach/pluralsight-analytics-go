# CLI vs GUI - Comparación de Versiones

## 📊 Tabla Comparativa

| Característica | CLI (`main.go`) | GUI (`main_gui.go`) |
|----------------|-----------------|---------------------|
| **Interfaz** | Terminal/Consola | Ventana gráfica |
| **Entrada de API Key** | Variable de entorno (.env) | Campo de texto enmascarado |
| **Selección de reportes** | Genera ambos siempre | Checkboxes para elegir |
| **Progreso** | Mensajes en consola | Barra de progreso animada |
| **Errores** | Texto en consola | Diálogos visuales |
| **Éxito** | Mensaje en consola | Diálogo con rutas de archivos |
| **Plataformas** | Mac, Windows, Linux | Mac, Windows, Linux |
| **Requiere terminal** | ✅ Sí | ❌ No |
| **Doble clic para ejecutar** | ❌ No | ✅ Sí |
| **Curva de aprendizaje** | Media | Baja |
| **Automatización** | Fácil (scripts) | Difícil |
| **Usuario objetivo** | Desarrolladores/DevOps | Usuarios finales |

## 🎯 ¿Cuándo usar cada versión?

### Usa la versión CLI si:
- ✅ Eres desarrollador o usuario técnico
- ✅ Necesitas automatizar la generación de reportes
- ✅ Quieres integrar con scripts o CI/CD
- ✅ Prefieres trabajar en terminal
- ✅ Necesitas ejecutar en servidores sin GUI
- ✅ Quieres programar tareas con cron/Task Scheduler

### Usa la versión GUI si:
- ✅ Prefieres interfaces gráficas
- ✅ No tienes experiencia con terminal
- ✅ Quieres una experiencia más intuitiva
- ✅ Necesitas feedback visual en tiempo real
- ✅ Quieres elegir qué reportes generar
- ✅ Prefieres no configurar variables de entorno

## 🔄 Funcionalidad Común

Ambas versiones:
- ✅ Se conectan a la API de Pluralsight GraphQL
- ✅ Obtienen todos los resultados de evaluaciones de habilidades
- ✅ Usan paginación (1000 registros por request)
- ✅ Generan reportes CSV con datos tabulares
- ✅ Generan reportes HTML con dashboard interactivo
- ✅ Guardan archivos en la carpeta `reports/`
- ✅ Usan timestamp en nombres de archivo
- ✅ Manejan errores de API
- ✅ Funcionan en Mac, Windows y Linux

## 📝 Ejemplos de Uso

### CLI Version

**Configuración inicial:**
```bash
# Crear archivo .env
echo "PLURALSIGHT_API_KEY=tu-api-key-aqui" > .env

# Ejecutar
go run main.go
```

**Salida:**
```
Starting Pluralsight report generation...
Using API endpoint: https://paas-api.pluralsight.com/graphql

Fetching skill assessment results...
Fetched 1000 skill assessment results. Total so far: 1000
Fetched 856 skill assessment results. Total so far: 1856

Generating CSV report...
Report generated successfully: pluralsight_report_20260605_123456.csv
Total records: 1856

Generating HTML report...
HTML report generated successfully: pluralsight_report_20260605_123456.html

✅ All reports generated successfully!
📊 CSV Report: reports/pluralsight_report_20260605_123456.csv
🌐 HTML Report: reports/pluralsight_report_20260605_123456.html
```

### GUI Version

**Pasos:**
1. Doble clic en el ejecutable
2. Pegar API Key en el campo (se muestra como ****)
3. Seleccionar tipos de reporte (ambos marcados por defecto)
4. Clic en "Generar Reporte"
5. Ver progreso en la barra animada
6. Recibir diálogo de éxito con rutas de archivos

**Ventajas:**
- No requiere crear archivo .env
- No requiere abrir terminal
- Feedback visual inmediato
- Diálogos de error claros

## 🔧 Instalación y Compilación

### CLI Version
```bash
# Instalar dependencias
go mod download

# Ejecutar directamente
go run main.go

# O compilar
go build -o pluralsight-report main.go
./pluralsight-report
```

### GUI Version
```bash
# Instalar dependencias
go mod download

# Compilar con script
./build.sh          # Mac/Linux
build.bat           # Windows

# O compilar manualmente
go build -o PluralsightReportGenerator main_gui.go
./PluralsightReportGenerator
```

## 💡 Casos de Uso Reales

### Escenario 1: Reporte Mensual Automatizado
**Mejor opción: CLI**

```bash
# Crear script mensual
#!/bin/bash
export PLURALSIGHT_API_KEY="tu-api-key"
cd /ruta/a/pluralsight
go run main.go

# Agregar a crontab
0 0 1 * * /ruta/al/script.sh
```

### Escenario 2: Gerente de Capacitación
**Mejor opción: GUI**

El gerente de capacitación necesita generar reportes ocasionalmente:
1. Abre la aplicación
2. Ingresa su API Key
3. Genera el reporte
4. Abre el HTML en su navegador
5. Analiza los datos visualmente

### Escenario 3: Análisis de Datos en Excel
**Mejor opción: CLI o GUI**

Ambas versiones generan el mismo CSV:
- CLI: Más rápido si ya tienes .env configurado
- GUI: Más intuitivo si es la primera vez

### Escenario 4: Integración con CI/CD
**Mejor opción: CLI**

```yaml
# GitHub Actions example
- name: Generate Pluralsight Report
  env:
    PLURALSIGHT_API_KEY: ${{ secrets.PLURALSIGHT_API_KEY }}
  run: |
    go run main.go
    # Upload reports as artifacts
```

## 🎨 Experiencia de Usuario

### CLI
```
Pros:
✅ Rápido para usuarios técnicos
✅ Fácil de automatizar
✅ Menor uso de recursos
✅ Funciona en servidores sin GUI
✅ Ideal para scripts

Contras:
❌ Requiere conocimientos de terminal
❌ Configuración de .env necesaria
❌ Menos intuitivo para no técnicos
❌ Sin feedback visual
```

### GUI
```
Pros:
✅ Muy intuitivo
✅ No requiere terminal
✅ Feedback visual en tiempo real
✅ Diálogos de error claros
✅ Selección flexible de reportes
✅ API Key enmascarada

Contras:
❌ Difícil de automatizar
❌ Requiere interacción manual
❌ Mayor uso de recursos
❌ No ideal para servidores
```

## 🚀 Recomendaciones

### Para Equipos Técnicos
- **Desarrollo**: CLI para pruebas rápidas
- **Producción**: CLI automatizado con cron
- **Ad-hoc**: GUI para reportes ocasionales

### Para Usuarios de Negocio
- **Siempre**: GUI
- **Capacitación**: Mostrar GUI primero
- **Soporte**: Proveer GUI con instrucciones visuales

### Para Administradores
- **Monitoreo**: CLI automatizado
- **Reportes ejecutivos**: GUI para generar, HTML para presentar
- **Auditoría**: CLI con logs

## 📦 Distribución

### CLI
```bash
# Distribuir binario
go build -o pluralsight-report main.go

# Incluir:
- pluralsight-report (binario)
- .env.example
- README.md
```

### GUI
```bash
# Distribuir binario
go build -o PluralsightReportGenerator main_gui.go

# Incluir:
- PluralsightReportGenerator (binario)
- QUICKSTART.md
- README_GUI.md
```

## 🔮 Futuro

### CLI
- [ ] Flags para personalizar salida
- [ ] Soporte para múltiples formatos
- [ ] Modo verbose/quiet
- [ ] Filtros por fecha

### GUI
- [ ] Selector de carpeta destino
- [ ] Filtros de fecha en GUI
- [ ] Vista previa de datos
- [ ] Configuración persistente
- [ ] Múltiples cuentas

---

**Conclusión**: Ambas versiones son válidas y útiles. La elección depende del usuario y el caso de uso. ¡Usa la que mejor se adapte a tus necesidades! 🎯
