# Meilisearch with SSR using HTMX

A simple example on how to develop a search widget with Server-Side Rendering using [Meilisearch](https://meilisearch.com/) and [HTMX](https://htmx.org/).

![image-20251111234206278](./README.assets/image-20251111234206278.png)

## Guide on how this was developed

Check out the [associated article](https://blog.mnguyen.fr/blog/2025-11-11-meilisearch-ssr)!

My blog is also using this search bar, so check it out [here](https://blog.mnguyen.fr/).

## How to run

```bash
docker-compose up -d
go run ./main.go
```

Many things has been hardcoded like the API Key, listening port, etc.

## License

MIT
