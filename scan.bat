@echo off
echo Menjalankan SonarScanner via Docker...

docker run --network=mynet --rm ^
  -v "%cd%":/usr/src ^
  sonarsource/sonar-scanner-cli ^
  -Dsonar.projectKey=golangtest ^
  -Dsonar.sources=/usr/src ^
  -Dsonar.host.url=http://host.docker.internal:9000 ^
  -Dsonar.token=sqp_4957771127540a06c3572e18a0fbb557080b6bad

echo.
echo Selesai menjalankan SonarScanner.
pause
