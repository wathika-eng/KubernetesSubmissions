var builder = WebApplication.CreateBuilder(args);

// Add services to the container.
// Learn more about configuring OpenAPI at https://aka.ms/aspnet/openapi
builder.Services.AddOpenApi();

var app = builder.Build();

// Configure the HTTP request pipeline.
if (app.Environment.IsDevelopment())
{
    app.MapOpenApi();
}
string port = Environment.GetEnvironmentVariable("PORT") ?? "5000";

Console.WriteLine($"Server started in port {port}");

app.MapGet("/", () =>
{
    return $"Server started in port {port}";
});

app.UseHttpsRedirection();

app.Run();