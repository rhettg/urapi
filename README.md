# Universal Resource API

A universal resource API is an API that accepts anything, and produces anything. Powered by an LLM.

Loosely inspired by [this post](https://apenwarr.ca/log/20251120) by Apenwarr and the concept of [Postel's Law](https://en.wikipedia.org/wiki/Robustness_principle):

> Be conservative in what you do, be liberal in what you accept from others.

This project is mostly a fun idea. It's powered by various LLMs and **results are never guaranteed**.

## Usage

### Accepting Content

Content can be submitted to the API as any resource:

```session
curl -X PUT https://<server>/data.json \
     -H "Content-Type: application/json" \
     -d '{"key": "value"}'
```

This resource is now stored and can be retrieved in any format:

```session
curl -H "Accept: text/xml" https://<server>/data.json
<data>
  <key>value</key>
</data>
```

```session
curl -H "Accept: image/jpeg" https://<server>/data.json
(binary JPEG data representing the JSON content)
```

Resources can also be queried:

```session
curl -H "Accept: text/plain" https://<server>/data.json/key
value

```

## Internals

The API uses a large language model (LLM) to interpret and convert between different content types. When a resource is submitted it's stored in persistent storage, available for processing in followup requests.

Requests are handled by an Agent, operating in a docker container with access to command line tools and the ability to read, write and run programs (often in Python.)

The Agent interprets the request and generates a result.

