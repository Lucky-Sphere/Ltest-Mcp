# Lucky Sphere API

Dummy sales data API with REST and MCP (Model Context Protocol) endpoints. Built with Go.

## Endpoints

### REST API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/sales` | List all sales |
| POST | `/api/sales` | Create a new sale |
| GET | `/api/sales/{id}` | Get sale by ID |
| GET | `/api/products` | List all products |
| GET | `/api/customers` | List all customers |
| GET | `/api/stats` | Sales statistics |

### MCP (SSE Transport)

`http://host:8080/mcp` — MCP server with SSE transport for AI agent integration.

**Tools:** `get_sales`, `get_sale`, `get_products`, `get_customers`, `get_stats`, `create_sale`

## Authentication

Set the `API_KEY` environment variable. All MCP endpoints require auth.

Accepted credential formats:
- `Authorization: Bearer <token>` header (used by LM Studio's **access token** field)
- `X-API-Key: <token>` header
- `?api_key=<token>` query parameter

REST endpoints are open (no auth required) for development use.

## Quick Start

```bash
export API_KEY=my-secret-key
go run .
```

Default port is `8080`. Override with `PORT`.

## Connecting with LM Studio

Use a tool-capable model (Qwen 3.5, Llama 3.x). Add an MCP server in **Settings > Integrations**:

| Field | Value |
|-------|-------|
| URL | `http://<host>:8080/mcp` |
| Access Token | `your-secret-key` |

Or manually in `mcp.json`:

```json
{
  "mcpServers": {
    "luckysphere": {
      "url": "http://172.21.244.193:8080/mcp",
      "headers": {
        "Authorization": "Bearer my-secret-key"
      }
    }
  }
}
```

> **WSL note:** If the server runs in WSL and LM Studio on Windows, use the WSL IP (`hostname -I`) instead of `localhost`.

Once connected, ask the model:
- *"List all sales"*
- *"Show me our products"*
- *"What are the sales stats?"*
- *"Give me details on sale #5"*
- *"Add a new sale"*

## Seed Data

Comes pre-loaded with 10 products, 10 customers, and 25 sales records.

## License

MIT
