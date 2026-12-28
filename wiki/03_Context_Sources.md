# 📡 Context Sources

> **Planned.** The interpreter does not run this yet. See [Language](02_Language.md) for what works.

Context can come from **URL, XML, JSON, DB, files, streams, webhooks, gRPC, env/vault**.

## HTTP/JSON
```copx
source user from http:get_json(
  url:"https://api.example.com/user/${env.USER_ID}",
  headers:{ "Authorization":"Bearer ${secrets.API_TOKEN}" },
  poll:"30s", cache_ttl:"20s",
  retry:{ attempts:3, backoff:"exp", base:"1s" }
) map { id: $.id, role: $.role }
```

## HTTP/XML
```copx
source inventory.items from http:get_xml(url:"https://feed.example.com/inv.xml", poll:"5m")
  map xml("items>item") as List { sku:xpath("./sku/text()"), qty:to_int(xpath("./qty/text()")) }
```

## DB/SQL
```copx
source inventory.items from db:query(
  dsn:"postgres://user:pass@db:5432/app",
  sql:"SELECT sku, qty FROM stock",
  poll:"1m", tx:"read_committed"
) map rows as List { sku: $.sku, qty: $.qty }
```

## Files (JSON/YAML/CSV)
```copx
source featureFlags from fs:read(path:"/etc/app/flags.json", on_change:true) map { * }
source inventory.items from fs:read_csv(path:"/data/items.csv", header:true) map rows as List { sku:$["SKU"], qty:to_int($["QTY"]) }
```

## Streams (Kafka/Rabbit)
```copx
source system.load from stream:kafka_consume(brokers:["k1:9092"], topic:"metrics.load", group:"copx")
  reduce avg(window:"30s") -> Float
```

## gRPC / Webhook / Env
```copx
source pricing from grpc:call(endpoint:"pricing:50051", method:"Pricing/GetCurrent", payload:{currency:"EUR"}, poll:"60s")
source user from webhook:accept(path:"/hooks/user_update", auth:"hmac-sha256", secret:"${secrets.WEBHOOK_SECRET}")
source secrets.API_TOKEN from vault:get(path:"kv/app/api_token") on_startup
```