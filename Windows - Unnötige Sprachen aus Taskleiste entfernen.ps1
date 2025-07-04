#Set-WinSystemLocale de-CH
#Set-WinUILanguageOverride -Language de-CH
#Set-WinUserLanguageList de-CH -Force
#Set-Culture de-CH

Set-WinSystemLocale (Get-Culture).Name
Set-WinUILanguageOverride -Language (Get-Culture).Name
Set-WinUserLanguageList (Get-Culture).Name -Force
Set-Culture (Get-Culture).Name

echo $(Get-Culture) is now your single and only system locale