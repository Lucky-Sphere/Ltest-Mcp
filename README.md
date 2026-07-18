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

### MCP

`POST /mcp` — JSON-RPC 2.0 endpoint for AI agent integration.

**Tools:** `get_sales`, `get_sale`, `get_products`, `get_customers`, `get_stats`, `create_sale`

## Authentication

The `/mcp` endpoint requires an API key. Set the `API_KEY` environment variable and pass it as the `X-API-Key` header:

```
X-API-Key: your-secret-key
```

Or as a query parameter:

```
POST /mcp?api_key=your-secret-key
```

REST endpoints are open (no auth required) for development use.

## Quick Start

```bash
# Set your API key
export API_KEY=my-secret-key

# Run the server
go run .

# or build and run
go build -o luckysphere-api .
./luckysphere-api
```

Default port is `8080`. Override with the `PORT` environment variable.

## Example MCP Usage

```json
// List tools
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/list"
}

// Call a tool
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "get_stats",
    "arguments": {}
  }
}
```

## Seed Data

Comes pre-loaded with 10 products, 10 customers, and 25 sales records.

## License

MIT
