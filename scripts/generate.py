#!/usr/bin/env python3
"""Generates the Go client from one of the kernel's contracts.

Reads schema/exponential-$CONTRACT.openapi.json (OpenAPI 3.1; CONTRACT=core|extended, default extended here)
and writes models_gen.go (the schemas as Go types) and
operations_gen.go (one method of Client per operation, with its parameters). Never edit those two files: change this
generator and run scripts/generate.sh, which also formats them with gofmt.

A construct of the contract this generator does not know is an error, never a guess: when the kernel's contract
starts using one, CI fails here and the generator learns it in the same pull request.
"""
import json
import os
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
CONTRACT = os.environ.get("CONTRACT", "extended")
if CONTRACT not in ("core", "extended"):
    sys.exit(f"FAIL CONTRACT={CONTRACT}: use core or extended")
SCHEMA = ROOT / "schema" / f"exponential-{CONTRACT}.openapi.json"
SOURCE = ROOT / "schema" / "SOURCE.json"
DOC_KEYS = {"description", "format", "minimum", "maximum", "deprecated", "example", "examples", "title", "default"}
# validation keywords: the server checks them, the types do not carry them
DOC_KEYS |= {"pattern", "minLength", "maxLength", "minItems", "maxItems", "uniqueItems", "exclusiveMinimum",
             "exclusiveMaximum", "multipleOf", "minimum", "maximum", "default", "title", "deprecated", "format"}
METHODS = ("get", "post", "put", "patch", "delete")


def fail(message):
    print(f"FAIL {message}", file=sys.stderr)
    sys.exit(1)


def words(name):
    text = re.sub(r"[^A-Za-z0-9]+", " ", name)
    text = re.sub(r"([a-z0-9])([A-Z])", r"\1 \2", text)
    text = re.sub(r"([A-Z]+)([A-Z][a-z])", r"\1 \2", text)
    return [w.lower() for w in text.split()]


INITIALISMS = {"id": "ID", "url": "URL", "uri": "URI", "api": "API", "html": "HTML", "xml": "XML", "http": "HTTP",
               "json": "JSON", "sdl": "SDL", "graphql": "GraphQL", "openapi": "OpenAPI", "vat": "VAT"}
GO_KEYWORDS = {"break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func",
               "go", "goto", "if", "import", "interface", "map", "package", "range", "return", "select", "struct",
               "switch", "type", "var"}


def pascal(name):
    return "".join(INITIALISMS.get(w, w[:1].upper() + w[1:]) for w in words(name))


def camel(name):
    parts = words(name)
    ident = parts[0] + "".join(INITIALISMS.get(w, w[:1].upper() + w[1:]) for w in parts[1:])
    return ident + "Value" if ident in GO_KEYWORDS else ident


def check_keys(schema, allowed, where):
    unknown = set(schema) - allowed - DOC_KEYS
    unknown = {k for k in unknown if not k.startswith("x-")}
    if unknown:
        fail(f"{where}: the generator does not know {sorted(unknown)}")


class Contract:
    def __init__(self, document):
        self.document = document
        self.types = {}  # name -> ("struct", fields, description) | ("enum", values, description, open) | ("alias", ir, description)
        self.param_enums = set()
        components = document.get("components", {})
        self.schemas = components.get("schemas", {})
        self.parameters = components.get("parameters", {})
        for name, schema in self.schemas.items():
            self.component(name, schema)
        self.operations = [self.operation(path, method, op)
                           for path, item in document["paths"].items()
                           for method, op in item.items() if method in METHODS]

    def register(self, name, entry):
        if name in self.types:
            fail(f"two types are named {name}")
        self.types[name] = entry

    def component(self, name, schema):
        if "allOf" in schema:
            check_keys(schema, {"allOf"}, name)
            parts = schema["allOf"]
            if len(parts) != 1 or set(parts[0]) != {"$ref"}:
                fail(f"{name}: allOf is supported with one $ref only")
            self.register(name, ("alias", ("ref", self.ref_name(parts[0]["$ref"])), schema.get("description")))
            return
        ir = self.parse(schema, name, open_enums=True)
        if ir != ("ref", name) and ir != ("enum", name):
            self.register(name, ("alias", ir, schema.get("description")))

    def ref_name(self, ref):
        prefix = "#/components/schemas/"
        if not ref.startswith(prefix) or ref[len(prefix):] not in self.schemas:
            fail(f"unknown $ref {ref}")
        return ref[len(prefix):]

    def parse(self, schema, hint, open_enums):
        """The type of a schema: ("int"), ("num"), ("bool"), ("str"), ("datetime"), ("ref", name), ("enum", name),
        ("list", ir), ("map"), ("null", ir)."""
        if "$ref" in schema:
            check_keys(schema, {"$ref"}, hint)
            return ("ref", self.ref_name(schema["$ref"]))
        if "oneOf" in schema:
            check_keys(schema, {"oneOf"}, hint)
            options = schema["oneOf"]
            rest = [o for o in options if o != {"type": "null"}]
            if len(rest) != 1:
                # one of several shapes (an object or a text ...): kept as the JSON it is
                return ("any",)
            return ("null", self.parse(rest[0], hint, open_enums))
        kind = schema.get("type")
        nullable = False
        if isinstance(kind, list):
            nullable = "null" in kind
            kinds = [k for k in kind if k != "null"]
            if len(kinds) != 1:
                # a value of several types ("string" or "integer" ...): kept as the JSON it is
                return ("any",)
            kind = kinds[0]
        if "enum" in schema:
            check_keys(schema, {"type", "enum"}, hint)
            if kind != "string":
                fail(f"{hint}: only string enums are supported")
            values = [v for v in schema["enum"] if v is not None]
            self.register(hint, ("enum", values, schema.get("description"), open_enums))
            if not open_enums:
                self.param_enums.add(hint)
            ir = ("enum", hint)
        elif kind == "integer":
            check_keys(schema, {"type"}, hint)
            ir = ("int",)
        elif kind == "number":
            check_keys(schema, {"type"}, hint)
            ir = ("num",)
        elif kind == "boolean":
            check_keys(schema, {"type"}, hint)
            ir = ("bool",)
        elif kind == "string":
            check_keys(schema, {"type"}, hint)
            ir = ("datetime",) if schema.get("format") == "date-time" else ("str",)
        elif kind == "array":
            check_keys(schema, {"type", "items"}, hint)
            ir = ("list", self.parse(schema["items"], hint + "Item", open_enums))
        elif kind == "object":
            check_keys(schema, {"type", "properties", "required", "additionalProperties"}, hint)
            if "properties" in schema:
                if schema.get("additionalProperties", False) not in (False,) and "additionalProperties" in schema:
                    fail(f"{hint}: properties with additionalProperties are not supported")
                self.struct(hint, schema)
                ir = ("ref", hint)
            else:
                extra = schema.get("additionalProperties", True)
                if extra is True or extra is False:
                    ir = ("map",)
                else:
                    # a map from names to values of one schema
                    ir = ("dict", self.parse(extra, hint + "Value", open_enums))
        elif kind is None and not (set(schema) - DOC_KEYS):
            # a schema without a type (any JSON value)
            ir = ("any",)
        else:
            fail(f"{hint}: the type {kind!r} is not supported")
        return ("null", ir) if nullable else ir

    def struct(self, name, schema):
        required = set(schema.get("required", []))
        fields = []
        self.register(name, ("struct", fields, schema.get("description")))
        for prop, sub in schema["properties"].items():
            ir = self.parse(sub, name + pascal(prop), open_enums=True)
            fields.append({"wire": prop, "ir": ir, "required": prop in required,
                           "description": sub.get("description"), "deprecated": sub.get("deprecated", False)})
        unknown = required - set(schema["properties"])
        if unknown:
            fail(f"{name}: required names unknown properties {sorted(unknown)}")

    def parameter(self, param, op_name):
        component = None
        if "$ref" in param:
            prefix = "#/components/parameters/"
            ref = param["$ref"]
            if not ref.startswith(prefix) or ref[len(prefix):] not in self.parameters:
                fail(f"unknown parameter {ref}")
            component = ref[len(prefix):]
            param = self.parameters[component]
        check_keys(param, {"name", "in", "required", "schema", "style", "explode"}, f"{op_name} parameter")
        if param["schema"].get("type") == "array" and (param.get("style", "form") != "form" or param.get("explode", True)):
            fail(f"{op_name}: the list parameter {param['name']} is supported as style form, explode false only")
        where = param["in"]
        if where not in ("path", "query", "header"):
            fail(f"{op_name}: parameters in {where} are not supported")
        hint = component if component else op_name + pascal(param["name"])
        if hint in self.types and self.types[hint][0] == "enum" and hint in self.param_enums:
            ir = ("enum", hint)
        else:
            ir = self.parse(param["schema"], hint, open_enums=False)
        if ir[0] == "null":
            ir = ir[1]
        if ir[0] in ("map", "dict", "null", "ref", "any") or (ir[0] == "list" and ir[1][0] not in ("int", "str", "enum")):
            fail(f"{op_name}: the parameter {param['name']} has a type that is not supported")
        return {"wire": param["name"], "in": where, "required": where == "path" or param.get("required", False),
                "ir": ir, "description": param.get("description")}

    def operation(self, path, method, op):
        check_keys(op, {"operationId", "tags", "summary", "parameters", "responses", "security", "requestBody"}, path)
        op_id = op.get("operationId") or fail(f"{path}: no operationId")
        params = [self.parameter(p, pascal(op_id)) for p in op.get("parameters", [])]
        body = None
        if "requestBody" in op:
            request = op["requestBody"]
            check_keys(request, {"required", "content"}, f"{op_id} requestBody")
            if set(request["content"]) != {"application/json"}:
                fail(f"{op_id}: only application/json request bodies are supported")
            body = {"ir": self.parse(request["content"]["application/json"]["schema"], pascal(op_id) + "Request",
                                     open_enums=True),
                    "required": request.get("required", False)}
        ok = op["responses"].get("200") or fail(f"{op_id}: no 200 answer")
        content = ok.get("content", {}).get("application/json") or fail(f"{op_id}: the 200 answer is not JSON")
        result = self.parse(content["schema"], pascal(op_id) + "Result", open_enums=True)
        segments = []
        for segment in path.strip("/").split("/"):
            match = re.fullmatch(r"\{(.+)\}", segment)
            if match:
                found = [p for p in params if p["in"] == "path" and p["wire"] == match.group(1)]
                if len(found) != 1:
                    fail(f"{op_id}: the path parameter {segment} is not described")
                segments.append(("param", found[0]))
            else:
                segments.append(("literal", segment))
        return {"id": op_id, "path": path, "method": method.upper(), "summary": op.get("summary"),
                "description": op.get("description"), "params": params, "body": body, "result": result,
                "segments": segments}




def go_type(ir, uses):
    kind = ir[0]
    if kind == "int":
        return "int64"
    if kind == "num":
        return "float64"
    if kind == "bool":
        return "bool"
    if kind == "str":
        return "string"
    if kind == "datetime":
        uses.add("time")
        return "time.Time"
    if kind in ("ref", "enum"):
        return ir[1]
    if kind == "list":
        return "[]" + go_type(ir[1], uses)
    if kind == "map":
        uses.add("encoding/json")
        return "map[string]json.RawMessage"
    if kind == "dict":
        return "map[string]" + go_type(ir[1], uses)
    if kind == "any":
        uses.add("encoding/json")
        return "json.RawMessage"
    if kind == "null":
        inner = go_type(ir[1], uses)
        return inner if ir[1][0] in ("list", "map", "dict", "any") else "*" + inner
    fail(f"no Go type for {ir}")


def comment(text, indent=""):
    lines = (text or "").strip().splitlines() or [""]
    return "\n".join(f"{indent}//{(' ' + line.strip()) if line.strip() else ''}" for line in lines)


def imports(uses):
    if not uses:
        return []
    if len(uses) == 1:
        return [f'import "{next(iter(uses))}"', ""]
    return ["import ("] + [f'\t"{u}"' for u in sorted(uses)] + [")", ""]


def header(source):
    return (f"// Code generated by scripts/generate.py from schema/{SCHEMA.name} "
            f"(schema {source['schemaHash']}). DO NOT EDIT.")


def models(contract, source):
    uses = set()
    body = ["// SchemaHash is the schema hash of the contract this client was generated from (X-Exponential-Schema).",
            f"const SchemaHash = {json.dumps(source['schemaHash'])}", ""]
    for name, entry in contract.types.items():
        if entry[0] == "struct":
            _, fields, description = entry
            body.append(comment(f"{name}: {description}" if description else f"{name} is the {name} schema of the contract."))
            body.append(f"type {name} struct {{")
            for i, field in enumerate(fields):
                if i:
                    body.append("")
                ident = pascal(field["wire"])
                ir = field["ir"]
                text = f"{ident}: {field['description']}" if field["description"] else f"{ident} is {field['wire']}."
                if "datetime" in repr(ir):
                    text += " A date and time (RFC 3339)."
                if field["required"] and ir[0] == "null":
                    text += " May be null."
                body.append(comment(text, "\t"))
                if field["deprecated"]:
                    body.append("\t//")
                    body.append("\t// Deprecated: the contract marks it deprecated.")
                tag = field["wire"]
                if not field["required"]:
                    if ir[0] not in ("null", "list", "map", "dict", "any"):
                        ir = ("null", ir)
                    tag += ",omitempty"
                body.append(f"\t{ident} {go_type(ir, uses)} `json:{json.dumps(tag)}`")
            body.append("}")
            body.append("")
        elif entry[0] == "enum":
            _, values, description, is_open = entry
            body.append(comment(f"{name}: {description}" if description else f"{name} is a value of the contract."))
            if is_open:
                body.append("//")
                body.append("// A newer installation may send a value that is not one of the constants.")
            body.append(f"type {name} string")
            body.append("")
            body.append(f"// The values of {name}.")
            body.append("const (")
            for i, value in enumerate(values):
                if i:
                    body.append("")
                const = name + pascal(value)
                body.append(f"\t// {const} is {json.dumps(value)}.")
                body.append(f"\t{const} {name} = {json.dumps(value)}")
            body.append(")")
            body.append("")
        else:
            _, ir, description = entry
            body.append(comment(f"{name}: {description}" if description else f"{name} is the {name} schema of the contract."))
            body.append(f"type {name} = {go_type(ir, uses)}")
            body.append("")
    out = [header(source), "", "package exponentialcms", ""] + imports(uses) + body
    return "\n".join(out).rstrip() + "\n"


def param_type(ir, uses):
    kind = ir[0]
    if kind in ("num", "bool"):
        return "*" + go_type(ir, uses)
    return go_type(ir, uses)


def param_value(ir, expr, uses):
    kind = ir[0]
    if kind == "list":
        item = param_value(ir[1], "v", uses)
        return f"joinValues({expr}, func(v {go_type(ir[1], uses)}) string {{ return {item} }})"
    if kind == "int":
        uses.add("strconv")
        return f"strconv.FormatInt({expr}, 10)"
    if kind == "num":
        uses.add("strconv")
        return f"strconv.FormatFloat(*{expr}, 'g', -1, 64)"
    if kind == "bool":
        uses.add("strconv")
        return f"strconv.FormatBool(*{expr})"
    if kind == "enum":
        return f"string({expr})"
    if kind == "str":
        return expr
    if kind == "datetime":
        uses.add("time")
        return f"{expr}.Format(time.RFC3339)"
    fail(f"no Go parameter value for {ir}")


def is_set(ir, expr):
    kind = ir[0]
    if kind == "list":
        return f"len({expr}) > 0"
    if kind in ("num", "bool"):
        return f"{expr} != nil"
    if kind == "int":
        return f"{expr} != 0"
    if kind == "datetime":
        return f"!{expr}.IsZero()"
    return f'{expr} != ""'


def operations(contract, source):
    uses = {"context"}
    body = []
    for op in contract.operations:
        name = pascal(op["id"])
        required = [p for p in op["params"] if p["required"]]
        optional = [p for p in op["params"] if not p["required"]]
        result = op["result"]
        result_type = go_type(result, uses)
        by_pointer = result[0] in ("ref",)
        if optional:
            body.append(f"// {name}Params are the optional parameters of {name}. A zero value is not sent.")
            body.append(f"type {name}Params struct {{")
            for i, p in enumerate(optional):
                if i:
                    body.append("")
                ident = pascal(p["wire"])
                text = f"{ident} ({p['wire']}, in {p['in']})"
                text += f": {p['description']}" if p["description"] else "."
                body.append(comment(text, "\t"))
                body.append(f"\t{ident} {param_type(p['ir'], uses)}")
            body.append("}")
            body.append("")
        summary = op["summary"] or op["id"]
        body.append(comment(f"{name}: {summary}"))
        body.append("//")
        tail = " params may be nil." if optional else ""
        body.append(f"// {op['method']} {op['path']} ({op['id']}).{tail}")
        if op["description"]:
            body.append("//")
            body.append(comment(op["description"]))
        args = ["ctx context.Context"]
        for p in required:
            args.append(f"{camel(p['wire'])} {param_type(p['ir'], uses)}")
        request_body = op["body"]
        if request_body:
            body_type = go_type(request_body["ir"], uses)
            if request_body["ir"][0] == "ref":
                body_type = "*" + body_type
            args.append(f"body {body_type}")
        if optional:
            args.append(f"params *{name}Params")
        ret = f"*{result_type}" if by_pointer else result_type
        body.append(f"func (c *Client) {name}({', '.join(args)}) ({ret}, *Response, error) {{")
        if optional:
            body.append("\tif params == nil {")
            body.append(f"\t\tparams = &{name}Params{{}}")
            body.append("\t}")
        segments = []
        for kind, value in op["segments"]:
            if kind == "literal":
                segments.append(json.dumps(value))
            else:
                segments.append(param_value(value["ir"], camel(value["wire"]), uses))
        wires = {p["wire"] for p in op["params"] if p["in"] == "query"}
        body.append(f"\tr := newRequest({json.dumps(op['id'])}, {json.dumps(op['method'])}, []string{{{', '.join(segments)}}}, "
                    f"{str('lang' in wires).lower()}, {str('imageAliases' in wires).lower()})")
        if request_body:
            body.append("\tr.body = body")
        for p in required:
            if p["in"] == "path":
                continue
            target = "r.query" if p["in"] == "query" else "r.header"
            body.append(f"\t{target}.Set({json.dumps(p['wire'])}, {param_value(p['ir'], camel(p['wire']), uses)})")
        for p in optional:
            target = "r.query" if p["in"] == "query" else "r.header"
            expr = "params." + pascal(p["wire"])
            body.append(f"\tif {is_set(p['ir'], expr)} {{")
            body.append(f"\t\t{target}.Set({json.dumps(p['wire'])}, {param_value(p['ir'], expr, uses)})")
            body.append("\t}")
        if by_pointer:
            body.append(f"\tout := new({result_type})")
            body.append("\tresp, err := c.do(ctx, r, out)")
        else:
            body.append(f"\tvar out {result_type}")
            body.append("\tresp, err := c.do(ctx, r, &out)")
        body.append("\tif err != nil {")
        body.append("\t\treturn nil, resp, err")
        body.append("\t}")
        body.append("\treturn out, resp, nil")
        body.append("}")
        body.append("")
    out = [header(source), "", "package exponentialcms", ""] + imports(uses) + body
    return "\n".join(out).rstrip() + "\n"


def main():
    document = json.loads(SCHEMA.read_text())
    if not str(document.get("openapi", "")).startswith("3.1"):
        fail("the contract is not OpenAPI 3.1")
    source = json.loads(SOURCE.read_text())
    contract = Contract(document)
    (ROOT / "models_gen.go").write_text(models(contract, source))
    (ROOT / "operations_gen.go").write_text(operations(contract, source))
    print(f"PASS {len(contract.types)} types, {len(contract.operations)} operations, schema {source['schemaHash']}")


if __name__ == "__main__":
    main()
