# Starts the built widget on real Windows and checks that it works.
# Overwrites Halo's saved readings, so quit Halo before running it.
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot
$dir = Get-ChildItem "$root/dist" -Directory | Select-Object -First 1
$data = "$env:LOCALAPPDATA\Halo"

# The bridge saves a reading and prints a status line.
$now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$json = '{"rate_limits":{"five_hour":{"used_percentage":42,"resets_at":' + ($now + 8040) + '},"seven_day":{"used_percentage":18,"resets_at":' + ($now + 280800) + '}}}'
if (Test-Path "$data\usage.json") { Remove-Item "$data\usage.json" }
$line = $json | & "$($dir.FullName)\halo-bridge.exe"
if ($LASTEXITCODE -or $line -notmatch '5h 42%.*7d 18%') { throw "Unexpected status line: $line" }
if (-not (Test-Path "$data\usage.json")) { throw 'No reading was saved' }

$before = if (Test-Path "$data\crash.log") { (Get-Item "$data\crash.log").Length } else { 0 }
$halo = Start-Process "$($dir.FullName)\Halo.exe" -PassThru
try {
    Start-Sleep 12
    if ($halo.HasExited) { throw "Halo closed by itself with code $($halo.ExitCode)" }
    $second = Start-Process "$($dir.FullName)\Halo.exe" -PassThru
    if (-not $second.WaitForExit(10000)) { $second.Kill(); throw 'A second copy kept running' }

    Add-Type @'
using System; using System.Runtime.InteropServices;
public static class Win {
  public struct Rect { public int L, T, R, B; }
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr FindWindowW(string c, string t);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out Rect r);
  [DllImport("user32.dll", EntryPoint = "GetWindowLongPtrW")] public static extern IntPtr GetStyle(IntPtr h, int i);
  [DllImport("user32.dll")] public static extern IntPtr SendMessageW(IntPtr h, uint m, IntPtr w, IntPtr l);
}
'@
    $h = [Win]::FindWindowW('HaloWidget', [NullString]::Value)
    if ($h -eq [IntPtr]::Zero -or -not [Win]::IsWindowVisible($h)) { throw 'The widget is not visible' }
    $r = New-Object Win+Rect
    [void][Win]::GetWindowRect($h, [ref]$r)
    if (($r.R - $r.L) -lt 200 -or ($r.B - $r.T) -lt 78) { throw 'The widget has the wrong size' }
    if (-not ([Win]::GetStyle($h, -20).ToInt64() -band 8)) { throw 'The widget is not always on top' }

    try {
        Add-Type -AssemblyName System.Drawing
        $shot = New-Object Drawing.Bitmap ($r.R - $r.L), ($r.B - $r.T)
        $g = [Drawing.Graphics]::FromImage($shot)
        $g.CopyFromScreen($r.L, $r.T, 0, 0, $shot.Size)
        $shot.Save("$root/dist/smoke.png")
    } catch { Write-Output "No screenshot: $_" }

    # Closing hides it to the tray and keeps the program running.
    [void][Win]::SendMessageW($h, 0x10, [IntPtr]::Zero, [IntPtr]::Zero)
    if ([Win]::IsWindowVisible($h)) { throw 'Close did not hide the widget' }
    Start-Sleep 3
    $halo.Refresh()
    if ($halo.HasExited) { throw 'Close ended the program' }
    $after = (Get-Item "$data\crash.log").Length
    if ($after -ne $before) { throw (Get-Content "$data\crash.log" -Raw) }
    $mb = { param($b) [math]::Round($b / 1MB, 1) }
    $text = "Halo works. Memory: $(& $mb $halo.WorkingSet64) MB in use, $(& $mb $halo.PrivateMemorySize64) MB private."
    Write-Output $text
    if ($env:GITHUB_ACTIONS) { Write-Output "::notice title=Smoke test::$text" }
} finally {
    if (-not $halo.HasExited) { $halo.Kill() }
}
