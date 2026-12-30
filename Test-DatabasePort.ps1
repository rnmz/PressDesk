$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\DatabasePort.ps1"
$busy = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0)
try {
    $busy.Start()
    $port = $busy.LocalEndpoint.Port
    try {
        Resolve-PressDeskDatabasePort -DatabasePort $port
        throw 'Accepted occupied port'
    } catch {
        if ($_ -notlike '*Try another -DatabasePort*') { throw }
    }
    $selected = Resolve-PressDeskDatabasePort
    if ($selected -eq $port -or $selected -lt 1) { throw 'Invalid default selection' }
} finally {
    $busy.Stop()
}
if ((Resolve-PressDeskDatabasePort -DatabasePort $port) -ne $port) { throw 'Ignored available port' }
try {
    Resolve-PressDeskLaunchPort -HttpPort $port -DatabasePort $port
    throw 'Accepted identical HTTP and database ports'
} catch {
    if ($_ -notlike '*Try another -DatabasePort*') { throw }
}
if ((Resolve-PressDeskDatabasePort -DatabasePort $port) -ne $port) { throw 'HTTP listener leaked' }
