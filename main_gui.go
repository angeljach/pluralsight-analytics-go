package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

const (
	graphqlEndpoint = "https://paas-api.pluralsight.com/graphql"
)

type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

type GraphQLResponse struct {
	Data   map[string]interface{} `json:"data"`
	Errors []GraphQLError         `json:"errors,omitempty"`
}

type GraphQLError struct {
	Message string `json:"message"`
}

type PageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type User struct {
	PSUserID  string `json:"psUserId"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type SkillAssessmentResult struct {
	ID                string `json:"id"`
	PlanID            string `json:"planId"`
	CompletedOn       string `json:"completedOn"`
	QuintileLevel     string `json:"quintileLevel"`
	TotalInteractions int    `json:"totalInteractions"`
	AssessmentID      string `json:"assessmentId"`
	MeasurementType   string `json:"measurementType"`
	SkillName         string `json:"skillName"`
	CreatedOn         string `json:"createdOn"`
	StartedOn         string `json:"startedOn"`
	IsCurrentScore    bool   `json:"isCurrentScore"`
	User              User   `json:"user"`
}

type SkillAssessmentResultsResponse struct {
	SkillAssessmentResults struct {
		Nodes    []SkillAssessmentResult `json:"nodes"`
		PageInfo PageInfo                `json:"pageInfo"`
	} `json:"skillAssessmentResults"`
}

func makeGraphQLRequest(apiKey, query string, variables map[string]interface{}) (*GraphQLResponse, error) {
	reqBody := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	req, err := http.NewRequest("POST", graphqlEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var graphqlResp GraphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&graphqlResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	if len(graphqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", graphqlResp.Errors)
	}

	return &graphqlResp, nil
}

func fetchSkillAssessmentResults(apiKey string, progressCallback func(string)) ([]SkillAssessmentResult, error) {
	query := `
	query skillAssessmentResults($first: Int, $after: String) {
	  skillAssessmentResults(first: $first, after: $after) {
		nodes {
		  id
		  planId
		  completedOn
		  quintileLevel
		  totalInteractions
		  assessmentId
		  measurementType
		  skillName
		  createdOn
		  startedOn
		  isCurrentScore
		  user {
			psUserId
			email
			firstName
			lastName
		  }
		}
		pageInfo {
		  hasNextPage
		  endCursor
		}
	  }
	}
	`

	var allResults []SkillAssessmentResult
	hasNextPage := true
	afterCursor := ""

	for hasNextPage {
		variables := map[string]interface{}{
			"first": 1000,
			"after": afterCursor,
		}

		resp, err := makeGraphQLRequest(apiKey, query, variables)
		if err != nil {
			return nil, err
		}

		var resultsResp SkillAssessmentResultsResponse
		dataBytes, err := json.Marshal(resp.Data)
		if err != nil {
			return nil, fmt.Errorf("error marshaling data: %w", err)
		}

		if err := json.Unmarshal(dataBytes, &resultsResp); err != nil {
			return nil, fmt.Errorf("error unmarshaling results: %w", err)
		}

		allResults = append(allResults, resultsResp.SkillAssessmentResults.Nodes...)
		progressCallback(fmt.Sprintf("Fetched %d skill assessment results. Total so far: %d",
			len(resultsResp.SkillAssessmentResults.Nodes), len(allResults)))

		hasNextPage = resultsResp.SkillAssessmentResults.PageInfo.HasNextPage
		afterCursor = resultsResp.SkillAssessmentResults.PageInfo.EndCursor
	}

	return allResults, nil
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func generateCSVReport(results []SkillAssessmentResult, outputFile string) error {
	reportsDir := "reports"
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return fmt.Errorf("error creating reports directory: %w", err)
	}

	outputPath := filepath.Join(reportsDir, outputFile)
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{
		"psUserId",
		"email",
		"firstName",
		"lastName",
		"skillAssessmentResults.quintileLevel",
		"skillAssessmentResults.totalInteractions",
		"skillAssessmentResults.measurementType",
		"skillAssessmentResults.skillName",
		"skillAssessmentResults.createdOn",
		"skillAssessmentResults.startedOn",
		"skillAssessmentResults.isCurrentScore",
	}

	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("error writing headers: %w", err)
	}

	for _, result := range results {
		row := []string{
			result.User.PSUserID,
			result.User.Email,
			result.User.FirstName,
			result.User.LastName,
			result.QuintileLevel,
			strconv.Itoa(result.TotalInteractions),
			result.MeasurementType,
			result.SkillName,
			result.CreatedOn,
			result.StartedOn,
			boolToString(result.IsCurrentScore),
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("error writing row: %w", err)
		}
	}

	return nil
}

func generateHTMLReport(results []SkillAssessmentResult, outputFile string) error {
	reportsDir := "reports"
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return fmt.Errorf("error creating reports directory: %w", err)
	}

	outputPath := filepath.Join(reportsDir, outputFile)
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	jsonData, err := json.Marshal(results)
	if err != nil {
		return fmt.Errorf("error marshaling results: %w", err)
	}

	htmlContent := `<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Pluralsight Skills Assessment Report</title>
    <script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0/dist/chart.umd.min.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/date-fns@3.0.0/index.min.js"></script>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 20px;
            min-height: 100vh;
        }
        
        .container {
            max-width: 1400px;
            margin: 0 auto;
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            overflow: hidden;
        }
        
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 40px;
            text-align: center;
        }
        
        .header h1 {
            font-size: 2.5em;
            margin-bottom: 10px;
            text-shadow: 2px 2px 4px rgba(0,0,0,0.2);
        }
        
        .header p {
            font-size: 1.2em;
            opacity: 0.9;
        }
        
        .filters {
            background: #f8f9fa;
            padding: 30px;
            border-bottom: 3px solid #667eea;
        }
        
        .filter-group {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin-bottom: 20px;
        }
        
        .filter-item {
            display: flex;
            flex-direction: column;
        }
        
        .filter-item label {
            font-weight: 600;
            margin-bottom: 8px;
            color: #333;
            font-size: 0.95em;
        }
        
        .filter-item input,
        .filter-item select {
            padding: 12px;
            border: 2px solid #ddd;
            border-radius: 8px;
            font-size: 1em;
            transition: all 0.3s;
        }
        
        .filter-item input:focus,
        .filter-item select:focus {
            outline: none;
            border-color: #667eea;
            box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
        }
        
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            padding: 30px;
        }
        
        .stat-card {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            border-radius: 15px;
            box-shadow: 0 10px 30px rgba(0,0,0,0.2);
            transition: transform 0.3s;
        }
        
        .stat-card:hover {
            transform: translateY(-5px);
        }
        
        .stat-card h3 {
            font-size: 0.9em;
            opacity: 0.9;
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .stat-card .value {
            font-size: 2.5em;
            font-weight: bold;
            margin-bottom: 5px;
        }
        
        .stat-card .label {
            font-size: 0.85em;
            opacity: 0.8;
        }
        
        .charts-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(500px, 1fr));
            gap: 30px;
            padding: 30px;
        }
        
        .chart-container {
            background: white;
            padding: 25px;
            border-radius: 15px;
            box-shadow: 0 5px 20px rgba(0,0,0,0.1);
            border: 1px solid #e0e0e0;
        }
        
        .chart-container h2 {
            color: #333;
            margin-bottom: 20px;
            font-size: 1.3em;
            border-bottom: 3px solid #667eea;
            padding-bottom: 10px;
        }
        
        .chart-wrapper {
            position: relative;
            height: 400px;
        }
        
        .table-container {
            padding: 30px;
        }
        
        .table-wrapper {
            overflow-x: auto;
            border-radius: 15px;
            box-shadow: 0 5px 20px rgba(0,0,0,0.1);
        }
        
        table {
            width: 100%;
            border-collapse: collapse;
            background: white;
        }
        
        thead {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
        }
        
        th {
            padding: 15px;
            text-align: left;
            font-weight: 600;
            text-transform: uppercase;
            font-size: 0.85em;
            letter-spacing: 0.5px;
        }
        
        td {
            padding: 15px;
            border-bottom: 1px solid #eee;
        }
        
        tbody tr:hover {
            background: #f8f9fa;
        }
        
        .badge {
            display: inline-block;
            padding: 5px 12px;
            border-radius: 20px;
            font-size: 0.85em;
            font-weight: 600;
        }
        
        .badge-expert { background: #10b981; color: white; }
        .badge-proficient { background: #3b82f6; color: white; }
        .badge-intermediate { background: #f59e0b; color: white; }
        .badge-novice { background: #ef4444; color: white; }
        .badge-default { background: #6b7280; color: white; }
        
        .no-data {
            text-align: center;
            padding: 60px;
            color: #999;
            font-size: 1.2em;
        }
        
        @media (max-width: 768px) {
            .charts-grid {
                grid-template-columns: 1fr;
            }
            
            .header h1 {
                font-size: 1.8em;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📊 Pluralsight Skills Assessment Report</h1>
            <p>Análisis Interactivo de Evaluaciones de Habilidades</p>
        </div>
        
        <div class="filters">
            <div class="filter-group">
                <div class="filter-item">
                    <label for="startDate">📅 Fecha Inicio</label>
                    <input type="date" id="startDate">
                </div>
                <div class="filter-item">
                    <label for="endDate">📅 Fecha Fin</label>
                    <input type="date" id="endDate">
                </div>
                <div class="filter-item">
                    <label for="skillFilter">🎯 Filtrar por Skill</label>
                    <select id="skillFilter">
                        <option value="">Todas las Skills</option>
                    </select>
                </div>
                <div class="filter-item">
                    <label for="levelFilter">📈 Filtrar por Nivel</label>
                    <select id="levelFilter">
                        <option value="">Todos los Niveles</option>
                        <option value="expert">Expert</option>
                        <option value="proficient-above-average">Proficient Above Average</option>
                        <option value="proficient-average">Proficient Average</option>
                        <option value="proficient-emerging">Proficient Emerging</option>
                    </select>
                </div>
            </div>
        </div>
        
        <div class="stats-grid" id="statsGrid"></div>
        
        <div class="charts-grid">
            <div class="chart-container">
                <h2>🎯 Top 10 Skills Más Evaluadas</h2>
                <div class="chart-wrapper">
                    <canvas id="topSkillsChart"></canvas>
                </div>
            </div>
            
            <div class="chart-container">
                <h2>📊 Distribución de Niveles</h2>
                <div class="chart-wrapper">
                    <canvas id="levelsChart"></canvas>
                </div>
            </div>
            
            <div class="chart-container">
                <h2>👥 Top 10 Usuarios Más Activos</h2>
                <div class="chart-wrapper">
                    <canvas id="topUsersChart"></canvas>
                </div>
            </div>
            
            <div class="chart-container">
                <h2>📈 Evaluaciones por Mes</h2>
                <div class="chart-wrapper">
                    <canvas id="timelineChart"></canvas>
                </div>
            </div>
            
            <div class="chart-container">
                <h2>🔄 Interacciones Promedio por Nivel</h2>
                <div class="chart-wrapper">
                    <canvas id="interactionsChart"></canvas>
                </div>
            </div>
            
            <div class="chart-container">
                <h2>📉 Tendencia de Evaluaciones (Últimos 30 días)</h2>
                <div class="chart-wrapper">
                    <canvas id="trendChart"></canvas>
                </div>
            </div>
        </div>
        
        <div class="table-container">
            <h2 style="margin-bottom: 20px; color: #333;">📋 Detalle de Evaluaciones</h2>
            <div class="table-wrapper">
                <table id="resultsTable">
                    <thead>
                        <tr>
                            <th>Usuario</th>
                            <th>Email</th>
                            <th>Skill</th>
                            <th>Nivel</th>
                            <th>Interacciones</th>
                            <th>Fecha Completado</th>
                        </tr>
                    </thead>
                    <tbody id="tableBody"></tbody>
                </table>
            </div>
        </div>
    </div>
    
    <script>
        const rawData = ` + "`" + string(jsonData) + "`" + `;
        let allResults = JSON.parse(rawData);
        let filteredResults = [...allResults];
        
        let charts = {};
        
        function initializeDateFilters() {
            const dates = allResults
                .map(r => r.completedOn)
                .filter(d => d)
                .map(d => new Date(d))
                .sort((a, b) => a - b);
            
            if (dates.length > 0) {
                const minDate = dates[0];
                const maxDate = dates[dates.length - 1];
                
                document.getElementById('startDate').value = minDate.toISOString().split('T')[0];
                document.getElementById('endDate').value = maxDate.toISOString().split('T')[0];
            }
        }
        
        function initializeSkillFilter() {
            const skills = [...new Set(allResults.map(r => r.skillName))].sort();
            const select = document.getElementById('skillFilter');
            
            skills.forEach(skill => {
                const option = document.createElement('option');
                option.value = skill;
                option.textContent = skill;
                select.appendChild(option);
            });
        }
        
        function applyFilters() {
            const startDate = document.getElementById('startDate').value;
            const endDate = document.getElementById('endDate').value;
            const skillFilter = document.getElementById('skillFilter').value;
            const levelFilter = document.getElementById('levelFilter').value;
            
            filteredResults = allResults.filter(result => {
                let matches = true;
                
                if (startDate && result.completedOn) {
                    matches = matches && new Date(result.completedOn) >= new Date(startDate);
                }
                
                if (endDate && result.completedOn) {
                    matches = matches && new Date(result.completedOn) <= new Date(endDate + 'T23:59:59');
                }
                
                if (skillFilter) {
                    matches = matches && result.skillName === skillFilter;
                }
                
                if (levelFilter) {
                    matches = matches && result.quintileLevel === levelFilter;
                }
                
                return matches;
            });
            
            updateDashboard();
        }
        
        function updateStats() {
            const totalAssessments = filteredResults.length;
            const uniqueUsers = new Set(filteredResults.map(r => r.user.email)).size;
            const uniqueSkills = new Set(filteredResults.map(r => r.skillName)).size;
            const avgInteractions = filteredResults.length > 0 
                ? (filteredResults.reduce((sum, r) => sum + r.totalInteractions, 0) / filteredResults.length).toFixed(1)
                : 0;
            
            const statsHTML = ` + "`" + `
                <div class="stat-card">
                    <h3>Total Evaluaciones</h3>
                    <div class="value">${totalAssessments.toLocaleString()}</div>
                    <div class="label">Completadas</div>
                </div>
                <div class="stat-card">
                    <h3>Usuarios Únicos</h3>
                    <div class="value">${uniqueUsers.toLocaleString()}</div>
                    <div class="label">Participantes</div>
                </div>
                <div class="stat-card">
                    <h3>Skills Evaluadas</h3>
                    <div class="value">${uniqueSkills.toLocaleString()}</div>
                    <div class="label">Diferentes</div>
                </div>
                <div class="stat-card">
                    <h3>Interacciones Promedio</h3>
                    <div class="value">${avgInteractions}</div>
                    <div class="label">Por Evaluación</div>
                </div>
            ` + "`" + `;
            
            document.getElementById('statsGrid').innerHTML = statsHTML;
        }
        
        function updateTopSkillsChart() {
            const skillCounts = {};
            filteredResults.forEach(r => {
                skillCounts[r.skillName] = (skillCounts[r.skillName] || 0) + 1;
            });
            
            const sortedSkills = Object.entries(skillCounts)
                .sort((a, b) => b[1] - a[1])
                .slice(0, 10);
            
            const ctx = document.getElementById('topSkillsChart');
            if (charts.topSkills) charts.topSkills.destroy();
            
            charts.topSkills = new Chart(ctx, {
                type: 'bar',
                data: {
                    labels: sortedSkills.map(s => s[0]),
                    datasets: [{
                        label: 'Evaluaciones',
                        data: sortedSkills.map(s => s[1]),
                        backgroundColor: 'rgba(102, 126, 234, 0.8)',
                        borderColor: 'rgba(102, 126, 234, 1)',
                        borderWidth: 2
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: { display: false }
                    },
                    scales: {
                        y: { beginAtZero: true }
                    }
                }
            });
        }
        
        function updateLevelsChart() {
            const levelCounts = {};
            filteredResults.forEach(r => {
                levelCounts[r.quintileLevel] = (levelCounts[r.quintileLevel] || 0) + 1;
            });
            
            const ctx = document.getElementById('levelsChart');
            if (charts.levels) charts.levels.destroy();
            
            charts.levels = new Chart(ctx, {
                type: 'doughnut',
                data: {
                    labels: Object.keys(levelCounts),
                    datasets: [{
                        data: Object.values(levelCounts),
                        backgroundColor: [
                            'rgba(16, 185, 129, 0.8)',
                            'rgba(59, 130, 246, 0.8)',
                            'rgba(245, 158, 11, 0.8)',
                            'rgba(239, 68, 68, 0.8)',
                            'rgba(107, 114, 128, 0.8)'
                        ],
                        borderWidth: 2
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: { position: 'bottom' }
                    }
                }
            });
        }
        
        function updateTopUsersChart() {
            const userCounts = {};
            filteredResults.forEach(r => {
                const userName = ` + "`${r.user.firstName} ${r.user.lastName}`" + `;
                userCounts[userName] = (userCounts[userName] || 0) + 1;
            });
            
            const sortedUsers = Object.entries(userCounts)
                .sort((a, b) => b[1] - a[1])
                .slice(0, 10);
            
            const ctx = document.getElementById('topUsersChart');
            if (charts.topUsers) charts.topUsers.destroy();
            
            charts.topUsers = new Chart(ctx, {
                type: 'bar',
                data: {
                    labels: sortedUsers.map(u => u[0]),
                    datasets: [{
                        label: 'Evaluaciones',
                        data: sortedUsers.map(u => u[1]),
                        backgroundColor: 'rgba(118, 75, 162, 0.8)',
                        borderColor: 'rgba(118, 75, 162, 1)',
                        borderWidth: 2
                    }]
                },
                options: {
                    indexAxis: 'y',
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: { display: false }
                    },
                    scales: {
                        x: { beginAtZero: true }
                    }
                }
            });
        }
        
        function updateTimelineChart() {
            const monthlyCounts = {};
            filteredResults.forEach(r => {
                if (r.completedOn) {
                    const date = new Date(r.completedOn);
                    const monthKey = ` + "`${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`" + `;
                    monthlyCounts[monthKey] = (monthlyCounts[monthKey] || 0) + 1;
                }
            });
            
            const sortedMonths = Object.entries(monthlyCounts).sort();
            
            const ctx = document.getElementById('timelineChart');
            if (charts.timeline) charts.timeline.destroy();
            
            charts.timeline = new Chart(ctx, {
                type: 'line',
                data: {
                    labels: sortedMonths.map(m => m[0]),
                    datasets: [{
                        label: 'Evaluaciones',
                        data: sortedMonths.map(m => m[1]),
                        borderColor: 'rgba(102, 126, 234, 1)',
                        backgroundColor: 'rgba(102, 126, 234, 0.1)',
                        tension: 0.4,
                        fill: true,
                        borderWidth: 3
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: { display: false }
                    },
                    scales: {
                        y: { beginAtZero: true }
                    }
                }
            });
        }
        
        function updateInteractionsChart() {
            const levelInteractions = {};
            const levelCounts = {};
            
            filteredResults.forEach(r => {
                const level = r.quintileLevel;
                levelInteractions[level] = (levelInteractions[level] || 0) + r.totalInteractions;
                levelCounts[level] = (levelCounts[level] || 0) + 1;
            });
            
            const avgInteractions = Object.keys(levelInteractions).map(level => ({
                level,
                avg: levelInteractions[level] / levelCounts[level]
            }));
            
            const ctx = document.getElementById('interactionsChart');
            if (charts.interactions) charts.interactions.destroy();
            
            charts.interactions = new Chart(ctx, {
                type: 'bar',
                data: {
                    labels: avgInteractions.map(i => i.level),
                    datasets: [{
                        label: 'Interacciones Promedio',
                        data: avgInteractions.map(i => i.avg),
                        backgroundColor: 'rgba(245, 158, 11, 0.8)',
                        borderColor: 'rgba(245, 158, 11, 1)',
                        borderWidth: 2
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: { display: false }
                    },
                    scales: {
                        y: { beginAtZero: true }
                    }
                }
            });
        }
        
        function updateTrendChart() {
            const now = new Date();
            const thirtyDaysAgo = new Date(now.getTime() - 30 * 24 * 60 * 60 * 1000);
            
            const dailyCounts = {};
            filteredResults.forEach(r => {
                if (r.completedOn) {
                    const date = new Date(r.completedOn);
                    if (date >= thirtyDaysAgo) {
                        const dayKey = date.toISOString().split('T')[0];
                        dailyCounts[dayKey] = (dailyCounts[dayKey] || 0) + 1;
                    }
                }
            });
            
            const sortedDays = Object.entries(dailyCounts).sort();
            
            const ctx = document.getElementById('trendChart');
            if (charts.trend) charts.trend.destroy();
            
            charts.trend = new Chart(ctx, {
                type: 'line',
                data: {
                    labels: sortedDays.map(d => d[0]),
                    datasets: [{
                        label: 'Evaluaciones Diarias',
                        data: sortedDays.map(d => d[1]),
                        borderColor: 'rgba(16, 185, 129, 1)',
                        backgroundColor: 'rgba(16, 185, 129, 0.1)',
                        tension: 0.4,
                        fill: true,
                        borderWidth: 3
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: { display: false }
                    },
                    scales: {
                        y: { beginAtZero: true }
                    }
                }
            });
        }
        
        function getLevelBadgeClass(level) {
            const levelMap = {
                'expert': 'badge-expert',
                'proficient-above-average': 'badge-proficient',
                'proficient-average': 'badge-proficient',
                'proficient-emerging': 'badge-intermediate',
                'novice': 'badge-novice'
            };
            return levelMap[level] || 'badge-default';
        }
        
        function formatLevelName(level) {
            const nameMap = {
                'expert': 'Expert',
                'proficient-above-average': 'Proficient Above Avg',
                'proficient-average': 'Proficient Average',
                'proficient-emerging': 'Proficient Emerging',
                'novice': 'Novice'
            };
            return nameMap[level] || level;
        }
        
        function updateTable() {
            const tbody = document.getElementById('tableBody');
            
            if (filteredResults.length === 0) {
                tbody.innerHTML = '<tr><td colspan="6" class="no-data">No hay datos para mostrar con los filtros seleccionados</td></tr>';
                return;
            }
            
            const rows = filteredResults.slice(0, 100).map(r => {
                const completedDate = r.completedOn ? new Date(r.completedOn).toLocaleDateString('es-ES') : 'N/A';
                return ` + "`" + `
                    <tr>
                        <td>${r.user.firstName} ${r.user.lastName}</td>
                        <td>${r.user.email}</td>
                        <td>${r.skillName}</td>
                        <td><span class="badge ${getLevelBadgeClass(r.quintileLevel)}">${formatLevelName(r.quintileLevel)}</span></td>
                        <td>${r.totalInteractions}</td>
                        <td>${completedDate}</td>
                    </tr>
                ` + "`" + `;
            }).join('');
            
            tbody.innerHTML = rows;
            
            if (filteredResults.length > 100) {
                tbody.innerHTML += ` + "`" + `<tr><td colspan="6" style="text-align: center; padding: 20px; color: #999;">Mostrando 100 de ${filteredResults.length} resultados</td></tr>` + "`" + `;
            }
        }
        
        function updateDashboard() {
            updateStats();
            updateTopSkillsChart();
            updateLevelsChart();
            updateTopUsersChart();
            updateTimelineChart();
            updateInteractionsChart();
            updateTrendChart();
            updateTable();
        }
        
        document.getElementById('startDate').addEventListener('change', applyFilters);
        document.getElementById('endDate').addEventListener('change', applyFilters);
        document.getElementById('skillFilter').addEventListener('change', applyFilters);
        document.getElementById('levelFilter').addEventListener('change', applyFilters);
        
        initializeDateFilters();
        initializeSkillFilter();
        updateDashboard();
    </script>
</body>
</html>`

	_, err = file.WriteString(htmlContent)
	if err != nil {
		return fmt.Errorf("error writing HTML content: %w", err)
	}

	return nil
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Pluralsight Report Generator")
	myWindow.Resize(fyne.NewSize(600, 400))

	apiKeyEntry := widget.NewPasswordEntry()
	apiKeyEntry.SetPlaceHolder("Ingresa tu API Key de Pluralsight")

	htmlCheck := widget.NewCheck("Reporte HTML", nil)
	htmlCheck.Checked = true

	csvCheck := widget.NewCheck("Reporte CSV", nil)
	csvCheck.Checked = true

	statusLabel := widget.NewLabel("Listo para generar reportes")
	progressBar := widget.NewProgressBarInfinite()
	progressBar.Hide()

	var generateButton *widget.Button
	generateButton = widget.NewButton("Generar Reporte", func() {
		apiKey := apiKeyEntry.Text
		if apiKey == "" {
			dialog.ShowError(fmt.Errorf("Por favor ingresa tu API Key"), myWindow)
			return
		}

		if !htmlCheck.Checked && !csvCheck.Checked {
			dialog.ShowError(fmt.Errorf("Selecciona al menos un tipo de reporte"), myWindow)
			return
		}

		generateButton.Disable()
		progressBar.Show()
		statusLabel.SetText("Obteniendo datos de Pluralsight...")

		go func() {
			results, err := fetchSkillAssessmentResults(apiKey, func(msg string) {
				statusLabel.SetText(msg)
			})

			if err != nil {
				progressBar.Hide()
				generateButton.Enable()
				statusLabel.SetText("Error: " + err.Error())
				dialog.ShowError(err, myWindow)
				return
			}

			if len(results) == 0 {
				progressBar.Hide()
				generateButton.Enable()
				statusLabel.SetText("No se encontraron resultados")
				dialog.ShowInformation("Sin resultados", "No se encontraron evaluaciones de habilidades.", myWindow)
				return
			}

			timestamp := time.Now().Format("20060102_150405")
			var generatedFiles []string

			if csvCheck.Checked {
				statusLabel.SetText("Generando reporte CSV...")
				csvFile := fmt.Sprintf("pluralsight_report_%s.csv", timestamp)
				if err := generateCSVReport(results, csvFile); err != nil {
					progressBar.Hide()
					generateButton.Enable()
					statusLabel.SetText("Error generando CSV: " + err.Error())
					dialog.ShowError(fmt.Errorf("Error generando CSV: %w", err), myWindow)
					return
				}
				generatedFiles = append(generatedFiles, "CSV: reports/"+csvFile)
			}

			if htmlCheck.Checked {
				statusLabel.SetText("Generando reporte HTML...")
				htmlFile := fmt.Sprintf("pluralsight_report_%s.html", timestamp)
				if err := generateHTMLReport(results, htmlFile); err != nil {
					progressBar.Hide()
					generateButton.Enable()
					statusLabel.SetText("Error generando HTML: " + err.Error())
					dialog.ShowError(fmt.Errorf("Error generando HTML: %w", err), myWindow)
					return
				}
				generatedFiles = append(generatedFiles, "HTML: reports/"+htmlFile)
			}

			progressBar.Hide()
			generateButton.Enable()
			statusLabel.SetText(fmt.Sprintf("✅ Reportes generados exitosamente! (%d registros)", len(results)))

			message := fmt.Sprintf("Se generaron los siguientes reportes:\n\n")
			for _, file := range generatedFiles {
				message += "📄 " + file + "\n"
			}

			dialog.ShowInformation("Éxito", message, myWindow)
		}()
	})

	content := container.NewVBox(
		widget.NewLabel("🔐 API Key de Pluralsight"),
		apiKeyEntry,
		widget.NewSeparator(),
		widget.NewLabel("📊 Tipos de Reporte"),
		htmlCheck,
		csvCheck,
		widget.NewSeparator(),
		generateButton,
		progressBar,
		widget.NewSeparator(),
		statusLabel,
	)

	myWindow.SetContent(container.NewPadded(content))
	myWindow.ShowAndRun()
}
