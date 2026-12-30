function Resolve-PressDeskDatabasePort {
    param([ValidateRange(1,65535)][int]$DatabasePort = 55438)

    $explicit = $PSBoundParameters.ContainsKey('DatabasePort')
    foreach ($candidate in $DatabasePort, 0) {
        $listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, $candidate)
        try {
            $listener.ExclusiveAddressUse = $true
            $listener.Start()
            $selected = $listener.LocalEndpoint.Port
            if ($candidate -eq 0) {
                Write-Warning "Database port $DatabasePort unavailable. Using $selected for this launch."
            }
            return $selected
        } catch [Net.Sockets.SocketException] {
            if ($explicit -or $candidate -eq 0) {
                throw "Cannot bind PostgreSQL on loopback. Try another -DatabasePort. $_"
            }
        } finally {
            $listener.Stop()
        }
    }
}

function Resolve-PressDeskLaunchPort {
    param([ValidateRange(1,65535)][int]$HttpPort, [int]$DatabasePort)
    $http = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, $HttpPort)
    try {
        try {
            $http.ExclusiveAddressUse = $true
            $http.Start()
        } catch [Net.Sockets.SocketException] {
            throw "HTTP port $HttpPort unavailable. Try another -Port. $_"
        }
        if ($PSBoundParameters.ContainsKey('DatabasePort')) {
            return Resolve-PressDeskDatabasePort -DatabasePort $DatabasePort
        }
        return Resolve-PressDeskDatabasePort
    } finally {
        $http.Stop()
    }
}
