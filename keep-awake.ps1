# keep-awake.ps1 — prevent display sleep on Windows until stopped (Ctrl+C).
# Uses SetThreadExecutionState(ES_CONTINUOUS | ES_DISPLAY_REQUIRED).
# State clears automatically when the process exits, so no cleanup needed.
# NOTE: the constants must be [uint32] — on Windows PowerShell 5.1 the bare
# literal 0x80000000 overflows to a negative Int32, which fails to convert to
# the uint parameter. (PowerShell 7+ parses it as Int64, so this only bites 5.1.)
$ES_CONTINUOUS       = [uint32]'0x80000000'
$ES_DISPLAY_REQUIRED = [uint32]'0x2'

Add-Type -Namespace Win32 -Name Power -MemberDefinition @"
[DllImport("kernel32.dll")]
public static extern uint SetThreadExecutionState(uint esFlags);
"@

[Win32.Power]::SetThreadExecutionState($ES_CONTINUOUS -bor $ES_DISPLAY_REQUIRED) | Out-Null
Write-Host "Display sleep blocked. Ctrl+C to stop."

while ($true) {
    Start-Sleep -Seconds 60
    # Refresh the assertion in case another tool cleared it
    [Win32.Power]::SetThreadExecutionState($ES_CONTINUOUS -bor $ES_DISPLAY_REQUIRED) | Out-Null
}
