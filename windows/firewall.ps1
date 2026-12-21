#Requires -RunAsAdministrator
$root = Join-Path $env:LOCALAPPDATA Salmon
$ip = Get-Content "$root\ip" -Raw
$nic = Get-NetIPAddress -IPAddress $ip -PrefixLength 24 -ErrorAction Stop
$net = $ip -replace '\.\d+$','.0/24'
New-NetFirewallRule -DisplayName 'Salmon iPhone HTTPS' -Name SalmonPhone -Direction Inbound -Action Allow -Protocol TCP -LocalPort 8443 -Program "$root\salmon.exe" -LocalAddress $ip -RemoteAddress $net -InterfaceAlias $nic.InterfaceAlias -EdgeTraversalPolicy Block -ErrorAction Stop
