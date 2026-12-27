# Initialisierung der Variablen für Spitzen
$processCpuPeak = @{}

# Endlosschleife, die regelmäßig die Prozessorauslastung prüft
while ($true) {
    # Holen der aktuellen CPU-Auslastung aller Prozesse
    $processes = Get-Process | Select-Object Id, ProcessName, CPU

    # Durchlaufen der Prozesse und Tracking der höchsten CPU-Spitze
    foreach ($process in $processes) {
        # Wenn der Prozess bereits im Dictionary existiert, vergleiche die aktuelle CPU mit der höchsten bisher ermittelten
        if ($processCpuPeak.ContainsKey($process.Id)) {
            # Wenn die aktuelle CPU höher ist, speichere den neuen Spitzenwert
            if ($process.CPU -gt $processCpuPeak[$process.Id]) {
                $processCpuPeak[$process.Id] = $process.CPU
            }
        } else {
            # Wenn der Prozess noch nicht existiert, füge ihn hinzu
            $processCpuPeak[$process.Id] = $process.CPU
        }
    }

    # Holen der 3 Prozesse mit den höchsten Spitzen
    $topCpuPeakProcesses = $processCpuPeak.GetEnumerator() | Sort-Object Value -Descending | Select-Object -First 3

    # Wenn es Prozesse mit Spitzenwerten gibt, zeige sie an
    if ($topCpuPeakProcesses) {
        Write-Host "Top 3 processes with the highest CPU peaks:"
        $topCpuPeakProcesses | ForEach-Object { 
            # Ausgabe der Prozess-ID, des Namens und der maximalen CPU-Auslastung
            [PSCustomObject]@{
                Id             = $_.Key
                ProcessName    = (Get-Process -Id $_.Key).ProcessName
                MaxCpuUsage    = $_.Value
            }
        } | Format-Table -AutoSize
    } else {
        Write-Host "No processes with significant CPU spikes found."
    }

    # 5 Sekunden warten, bevor das Skript erneut läuft
    Start-Sleep -Seconds 5
}
