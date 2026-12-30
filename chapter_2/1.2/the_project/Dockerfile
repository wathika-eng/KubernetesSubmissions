FROM mcr.microsoft.com/dotnet/sdk:11.0-alpine AS build

WORKDIR /src

COPY the_project.csproj ./

RUN dotnet restore

COPY . .

RUN dotnet publish -c Release -o /app/publish --no-restore

FROM mcr.microsoft.com/dotnet/aspnet:11.0-resolute-chiseled AS runtime

WORKDIR /app

COPY --from=build /app/publish .

USER $APP_UID

EXPOSE 8080

ENTRYPOINT [ "dotnet", "the_project.dll"]