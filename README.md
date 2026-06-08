# Pluralsight User and Skill Assessment Report Generator (Go)

This Go program generates CSV and HTML reports of all users with their skill assessment results from Pluralsight using the GraphQL API.

## 🎨 NEW: GUI Version Available!

We now offer a **cross-platform GUI application** that works on both Mac and Windows!

**Features:**
- 🔐 Masked API Key input for security
- ☑️ Checkboxes to select report types (HTML and CSV)
- 📊 Real-time progress indicator
- 🎯 User-friendly interface

**Quick Start:**
- See [`QUICKSTART.md`](QUICKSTART.md) for installation instructions
- See [`README_GUI.md`](README_GUI.md) for detailed documentation
- See [`GUI_FEATURES.md`](GUI_FEATURES.md) for feature details

**To build the GUI:**
```bash
# Mac/Linux
./build.sh

# Windows
build.bat
```

---

## CLI Version (Original)

This is the command-line version that generates reports using environment variables.

## Required Fields

The report includes the following information:
- psUserId
- email
- firstName
- lastName
- skillAssessmentResults.quintileLevel
- skillAssessmentResults.totalInteractions
- skillAssessmentResults.measurementType
- skillAssessmentResults.skillName
- skillAssessmentResults.createdOn
- skillAssessmentResults.startedOn
- skillAssessmentResults.isCurrentScore

## Prerequisites

1. **Pluralsight API Key**: You need a valid API key from Pluralsight. Only plan admins can generate API keys.
   - Go to https://developer.pluralsight.com/manage-keys
   - Generate a new API key

2. **Go**: Go 1.21 or higher

## Installation

1. Clone or navigate to the pluralsight-go directory
2. Download dependencies:
```bash
go mod download
```

Or use go mod tidy to ensure dependencies are properly managed:
```bash
go mod tidy
```

## Usage

1. Create a `.env` file in the same directory as the program and add your API key:
```bash
PLURALSIGHT_API_KEY=your-api-key-here
```

You can copy the example file:
```bash
cp .env.example .env
```

Then edit `.env` and replace `your-api-key-here` with your actual API key.

2. Run the program:
```bash
go run main.go
```

Or build and run:
```bash
go build -o pluralsight-report
./pluralsight-report
```

## Output

The program will generate two files in the `reports/` directory:
- **CSV Report**: `pluralsight_report_YYYYMMDD_HHMMSS.csv` - Tabular data for Excel/analysis
- **HTML Report**: `pluralsight_report_YYYYMMDD_HHMMSS.html` - Interactive dashboard with charts and filters

## Notes

- The program uses pagination to fetch all records (1000 records per request)
- Skill assessment results include user information, so we fetch from that endpoint directly
- The API endpoint is: https://paas-api.pluralsight.com/graphql
- Authentication is done via Bearer token in the Authorization header
- The program uses the `godotenv` library to load environment variables from a `.env` file

## Troubleshooting

- If you get an authentication error, verify your API key is correct and you have the necessary permissions
- If you get a rate limit error, the program already uses the recommended 1000 records per request limit
- For more information about the Pluralsight GraphQL API, visit: https://developer.pluralsight.com/

## Dependencies

### CLI Version
- github.com/joho/godotenv v1.5.1 - For loading environment variables from .env files

### GUI Version
- fyne.io/fyne/v2 v2.4.5 - Cross-platform GUI framework
- github.com/joho/godotenv v1.5.1 - For loading environment variables (optional in GUI)
