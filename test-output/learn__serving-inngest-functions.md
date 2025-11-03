Inngest tourSetting up your Inngest app
With Inngest, you define functions or workflows using the SDK and deploy them to whatever platform or cloud provider you want including including serverless and container runtimes.
For Inngest to remotely execute your functions, you will need to set up a connection between your app and Inngest. This can be done in one of two ways:
serve()Serve your Inngest functions by creating an HTTP endpoint in your application.Ideal for:Serverless platforms like Vercel, Lambda, etc.Adding Inngest to an existing API.Zero changes to your CI/CD pipelineconnect()Connect to Inngest's servers using out-bound WebSocket connection.Ideal for:Container runtimes (Kubernetes, Docker, etc.)Latency sensitive applicationsHorizontal scaling with workers
Inngest functions are portable, so you can migrate between serve() and connect() as well as cloud providers.
Serving Inngest functions
TypeScriptGoPythonInngest provides a serve() handler which adds an API endpoint to your router. You expose your functions to Inngest through this HTTP endpoint. To make automated deploys much easier, the endpoint needs to be defined at /api/inngest (though you can change the API path)../api/inngest.tsCopyCopied// All serve handlers have the same arguments:
serve({
 client: inngest, // a client created with new Inngest()
 functions: \[fnA, fnB\], // an array of Inngest functions to serve, created with inngest.createFunction()
 /\\* Optional extra configuration \*/
});
Supported frameworks and platforms
Astro
AWS Lambda
Bun
Cloudflare Pages
Cloudflare Workers
DigitalOcean Functions
ElysiaJS
Express

Fastify
Fresh (Deno)
Google Cloud Run Functions
Firebase Cloud functions
H3
Hono
Koa
NestJS

Next.js
Nitro
Nuxt
Redwood
Remix
SvelteKit
Tanstack Start
You can also create a custom serve handler for any framework or platform not listed here - read more here.Want us to add support for another framework? Open an issue on GitHub or tell us about it on our Discord.Framework: Astro v3.8.0+Add the following to ./src/pages/api/inngest.ts:CopyCopiedimport { serve } from "inngest/astro";
import { functions, inngest } from "../../inngest";

export const { GET, POST, PUT } = serve({
 client: inngest,
 functions,
});
See the Astro example for more information.Framework: AWS Lambda v1.5.0+We recommend using Lambda function URLs to trigger your functions, as these require no other configuration or cost.Alternatively, you can use an API Gateway to route requests to your Lambda. The handler supports API Gateway V1 and API Gateway V2. If you are running API Gateway behind a proxy or have some other configuration, you may have to specify the serveHost and servePath options when calling serve() to ensure Inngest knows the URL where you are serving your functions. See Configuring the API path for more details.v3v2CopyCopiedimport { serve } from "inngest/lambda";
import { inngest } from "./client";
import fnA from "./fnA"; // Your own function

export const handler = serve({
 client: inngest,
 functions: \[fnA\],
});
Bun.serve()You can use the inngest/bun handler with Bun.serve() for a lightweight
Inngest server:index.tsCopyCopiedimport { serve } from "inngest/bun";
import { functions, inngest } from "./inngest";

Bun.serve({
 port: 3000,
 routes: {
 // ...other routes...
 "/api/inngest": (request: Request) => {
 return serve({ client: inngest, functions })(request);
 },
 },
});
See the Bun example for more information.Framework: Cloudflare Pages FunctionsYou can import the Inngest API server when using Cloudflare pages functions within /functions/api/inngest.js:v3v2CopyCopiedimport { serve } from "inngest/cloudflare";
import { inngest } from "../../inngest/client";
import fnA from "../../inngest/fnA"; // Your own function

export const onRequest = serve({
 client: inngest,
 functions: \[fnA\],
});
Framework: Cloudflare Workers v3.19.15+You can export "inngest/cloudflare"'s serve() as your Cloudflare Worker:CopyCopiedimport { serve } from "inngest/cloudflare";
import { inngest } from "./client";
import fnA from "./fnA";

export default {
 fetch: serve({
 client: inngest,
 functions: \[fnA\],
 // We suggest explicitly defining the path to serve Inngest functions
 servePath: "/api/inngest",
 }),
};
To automatically pass environment variables defined with Wrangler to Inngest function handlers, use the Cloudflare Workers bindings middleware.Local development with WranglerWhen developing locally with Wrangler and the --remote flag, your code is
deployed and run remotely. To use this with a local Inngest Dev Server, you must
use a tool such as ngrok or
localtunnel to allow access to
the Dev Server from the internet.CopyCopiedngrok http 8288
wrangler.tomlCopyCopied\[vars\]
\# The URL of your tunnel. This enables the "cloud" worker to access the local Dev Server
INNGEST\_DEV = "https://YOUR\_TUNNEL\_URL.ngrok.app"
\# This may be needed:
\# The URL of your local server. This enables the Dev Server to access the app at this local URL
\# You may have to change this URL to match your local server if running on a different port.
\# Without this, the "cloud" worker may attempt to redirect Inngest to the wrong URL.
INNGEST\_SERVE\_HOST = "http://localhost:8787"
See an example of this in the Hono framework example on GitHub.Framework: DigitalOcean FunctionsThe DigitalOcean serve function allows you to deploy Inngest to DigitalOcean serverless functions.
Because DigitalOcean does not provide the request URL in its function arguments, you must include
the function URL and path when configuring your handler:v3v2CopyCopiedimport { serve } from "inngest/digitalocean";
import { inngest } from "./src/inngest/client";
import fnA from "./src/inngest/fnA"; // Your own function

const main = serve({
 client: inngest,
 functions: \[fnA\],
 // Your digitalocean hostname. This is required otherwise your functions won't work.
 serveHost: "https://faas-sfo3-your-url.doserverless.co",
 // And your DO path, also required.
 servePath: "/api/v1/web/fn-your-uuid/inngest",
});

// IMPORTANT: Makes the function available as a module in the project.
// This is required for any functions that require external dependencies.
module.exports.main = main;
Inngest functions can also be deployed to DigitalOcean's App Platform or Droplets.Framework: ElysiaJSFor deployment options, Elysia can compile to a binary or to JavaScript, or you can deploy with Docker or Railway.src/index.tsCopyCopiedimport { Elysia } from "elysia";
import { serve } from "inngest/bun";
import { functions, inngest } from "./inngest";

const handler = serve({
 client: inngest,
 functions,
});

const inngestHandler = new Elysia().all("/api/inngest", ({ request }) =>
 handler(request)
);

// register the handler with Elysia
const app = new Elysia()
.use(inngestHandler)

Elysia's use function expects a single argument. We make use of the all method for the inngest api route to handle the expected
methods and then get the request off of the context object passed to elysia handlers.See the ElysiaJS
example
for more information.Framework: ExpressYou can serve Inngest functions within your existing Express app, deployed to any hosting provider
like Render, Fly, AWS, K8S, and others:v3v2CopyCopiedimport { serve } from "inngest/express";
import { inngest } from "./src/inngest/client";
import fnA from "./src/inngest/fnA"; // Your own function

// Important: ensure you add JSON middleware to process incoming JSON POST payloads.
app.use(express.json());
app.use(
 // Expose the middleware on our recommended path at \`/api/inngest\`.
 "/api/inngest",
 serve({ client: inngest, functions: \[fnA\] })
);
You must ensure you're using the express.json() middleware otherwise your functions won't be
executed. Note - You may need to set express.json()'s limit option to something higher than the default 100kb to support larger event payloads and function state.See the Express
example
for more information.Streaming v3.39.2+Express can also stream responses back to Inngest, potentially allowing much
longer timeouts.To enable this, set add the streaming: "force" option to your serve handler:CopyCopiedconst handler = serve({
 client: inngest,
 functions: \[...fns\],
 streaming: "force",
});
For more information, check out the Streaming page.Framework: Fastify v2.6.0+You can serve Inngest functions within your existing Fastify app.We recommend using the exported inngestFastify plugin, though we also expose a generic serve() function if you'd like to manually create a route.PluginCustom route (v3)Custom route (v2)CopyCopiedimport Fastify from "fastify";
import { fastifyPlugin } from "inngest/fastify";
import { inngest, fnA } from "./inngest";

const fastify = Fastify();

fastify.register(fastifyPlugin, {
 client: inngest,
 functions: \[fnA\],
 options: {},
});

fastify.listen({ port: 3000 }, function (err, address) {
 if (err) {
 fastify.log.error(err);
 process.exit(1);
 }
});
See the Fastify example for more information.Framework: Fresh (Deno)Inngest works with Deno's Fresh
framework via the esm.sh CDN. Add the serve handler to ./api/inngest.ts as follows:v3v2CopyCopiedimport { serve } from "https://esm.sh/inngest/deno/fresh";
import { inngest } from "./src/inngest/client.ts";
import fnA from "./src/inngest/fnA"; // Your own function

export const handler = serve({
 client: inngest,
 functions: \[fnA\],
});
Framework: Google Cloud Run FunctionsGoogle's Functions Framework has an Express-compatible API which enables you to use the Express serve handler to deploy your Inngest functions to Google Cloud Run. This is an example of a function:v3v2CopyCopiedimport \* as ff from "@google-cloud/functions-framework";
import { serve } from "inngest/express";
import { inngest } from "./src/inngest/client";
import fnA from "./src/inngest/fnA"; // Your own function

ff.http(
 "inngest",
 serve({
 client: inngest,
 functions: \[fnA\],
 servePath: "/",
 })
);
You can run this locally with npx @google-cloud/functions-framework --target=inngest which will serve your Inngest functions on port 8080.See the Google Cloud Functions example for more information.1st generation Cloud Run Functions are not officially supported. Using one may result in a signature verification error.Framework: Firebase Cloud FunctionsBased on the Google Cloud Function architecture, the Firebase Cloud Functions provide a different API to serve functions using onRequest:CopyCopiedimport { onRequest } from "firebase-functions/v2/https";

import { serve } from "inngest/express";
import { inngest as inngestClient } from "./inngest/client";

export const inngest = onRequest(
 serve({
 client: inngestClient,
 functions: \[/\* ...functions... \*/\],
 })
);
Firebase Cloud Functions require configuring INNGEST\_SERVE\_PATH with the custom function path.For example, for a project named inngest-firebase-functions deployed on the us-central1 region, the INNGEST\_SERVE\_PATH value will be as follows:CopyCopied/inngest-firebase-functions/us-central1/inngest/
To serve your Firebase Cloud Function locally, use the following command:CopyCopiedfirebase emulators:start
Please note that you'll need to start your Inngest Local Dev Server with the -u flag to match our Firebase Cloud Function's custom path as follows:CopyCopiednpx inngest-cli@latest dev -u http://127.0.0.1:5001/inngest-firebase-functions/us-central1/inngest
The above command example features a project named inngest-firebase-functions deployed on the us-central1 region.Framework: H3 v2.7.0+Inngest supports H3 and frameworks built upon it. Here's a simple H3 server that hosts serves an Inngest function.index.jsv3v2CopyCopiedimport { createApp, eventHandler, toNodeListener } from "h3";
import { serve } from "inngest/h3";
import { createServer } from "node:http";
import { inngest } from "./inngest/client";
import fnA from "./inngest/fnA";

const app = createApp();
app.use(
 "/api/inngest",
 eventHandler(
 serve({
 client: inngest,
 functions: \[fnA\],
 })
 )
);

createServer(toNodeListener(app)).listen(process.env.PORT \|\| 3000);
See the github.com/unjs/h3 repository for more information about how to host an H3 endpoint.Framework: HonoInngest supports the Hono framework which is popularly deployed to Cloudflare Workers. Add the following to ./src/index.ts:CopyCopiedimport { Hono } from "hono";
import { serve } from "inngest/hono";
import { functions, inngest } from "./inngest";

const app = new Hono();

app.on(
 \["GET", "PUT", "POST"\],
 "/api/inngest",
 serve({
 client: inngest,
 functions,
 })
);

export default app;
To automatically pass environment variables defined with Wrangler to Inngest function handlers, use the Hono bindings middleware.If you're using Hono with Cloudflare's Wrangler CLI in "cloud" mode, follow the documentation above for Cloudflare Workers.See the Hono example for more information.Framework: Koa v3.6.0+Add the following to your routing file:CopyCopiedimport { serve } from "inngest/koa";
import Koa from "koa";
import bodyParser from "koa-bodyparser";
import { functions, inngest } from "./inngest";

const app = new Koa();
app.use(bodyParser()); // make sure we're parsing incoming JSON

const handler = serve({
 client: inngest,
 functions,
});

app.use((ctx) => {
 if (ctx.request.path === "/api/inngest") {
 return handler(ctx);
 }
});
See the Koa example for more information.Framework: NestJSAdd the following to ./src/main.ts:CopyCopiedimport { Logger } from '@nestjs/common';
import { NestFactory } from '@nestjs/core';
import { NestExpressApplication } from '@nestjs/platform-express';
import { serve } from 'inngest/express';

import { inngest } from '@modules/common/inngest/client';
import { getInngestFunctions } from '@modules/common/inngest/functions';

import { AppModule } from './app.module';
import { AppService } from './app.service';

async function bootstrap() {
 const app = await NestFactory.create(AppModule, {
 bodyParser: true,
 });

 // Setup inngest
 app.useBodyParser('json', { limit: '10mb' });

 // Inject Dependencies into inngest functions

 const logger = app.get(Logger);
 const appService = app.get(AppService);

 // Pass dependencies into this function
 const inngestFunctions = getInngestFunctions({
 appService,
 logger,
 });

 // Register inngest endpoint
 app.use(
 '/api/inngest',
 serve({
 client: inngest,
 functions: inngestFunctions,
 }),
 );

 // Start listening for http requests
 await app.listen(3000);
}

bootstrap();
See the NestJS example for more information.Framework: Next.jsInngest has first class support for Next.js API routes, allowing you to easily create the Inngest API. Both the App Router and the Pages Router are supported. For the App Router, Inngest requires GET, POST, and PUT methods.App RouterPages RouterCopyCopied// src/app/api/inngest/route.ts
import { serve } from "inngest/next";
import { inngest } from "../../../inngest/client";
import fnA from "../../../inngest/fnA"; // Your own functions

export const { GET, POST, PUT } = serve({
 client: inngest,
 functions: \[fnA\],
});
Streaming v1.8.0+Next.js Functions hosted on Vercel with Fluid compute can stream responses back to Inngest which can help you reach the maximum duration of 800s (13m20s) provided you are on a paid Vercel plan.To enable this, add the streaming: "force" option to your serve handler:Next.js 13+ on Fluid computeCopyCopiedexport const { GET, POST, PUT } = serve({
 client: inngest,
 functions: \[...fns\],
 streaming: "force",
});
Edge runtimeIf you are not using Vercel Fluid compute, you can also stream responses to Inngest by running on their edge runtime.To enable this, set your runtime to "edge" and add the streaming: "allow" option to your serve handler:Next.js 13+CopyCopiedexport const runtime = "edge";

export const { GET, POST, PUT } = serve({
 client: inngest,
 functions: \[...fns\],
 streaming: "allow",
});
Older versions (Next.js 12)v3v2CopyCopiedexport const config = {
 runtime: "edge",
};

const handler = serve({
 client: inngest,
 functions: \[...fns\],
 streaming: "allow",
});
For more information, check out the Streaming page.Framework: Nitro v3.24.0Add the following to ./server/routes/api/inngest.ts:CopyCopiedimport { serve } from "inngest/nitro";
import { inngest } from "~~/inngest/client";
import fnA from "~~/inngest/fnA"; // Your own function

export default eventHandler(
 serve({
 client: inngest,
 functions: \[fnA\],
 })
);
See the Nitro example for more information.Framework: Nuxt v0.9.2+Inngest has first class support for Nuxt server routes, allowing you to easily create the Inngest API.Add the following within ./server/api/inngest.ts:v3v2CopyCopiedimport { serve } from "inngest/nuxt";
import { inngest } from "~~/inngest/client";
import fnA from "~~/inngest/fnA"; // Your own function

export default defineEventHandler(
 serve({
 client: inngest,
 functions: \[fnA\],
 })
);
See the Nuxt example for more information.Framework: RedwoodAdd the following to api/src/functions/inngest.ts:v3v2CopyCopiedimport { serve } from "inngest/redwood";
import { inngest } from "src/inngest/client";
import fnA from "src/inngest/fnA"; // Your own function

export const handler = serve({
 client: inngest,
 functions: \[fnA\],
 servePath: "/api/inngest",
});
You should also update your redwood.toml to add apiUrl = "/api", ensuring your API is served
at the /api root.Framework: RemixAdd the following to ./app/routes/api.inngest.ts:v3v2CopyCopied// app/routes/api.inngest.ts
import { serve } from "inngest/remix";
import { inngest } from "~/inngest/client";
import fnA from "~/inngest/fnA";

const handler = serve({
 client: inngest,
 functions: \[fnA\],
});

export { handler as action, handler as loader };
See the Remix example for more information.Streaming v2.3.0+Remix Edge Functions hosted on Vercel can also stream responses back to Inngest, giving you a much higher request timeout of 15 minutes (up from 10 seconds on the Vercel Hobby plan!).To enable this, set your runtime to "edge" (see Quickstart for Using Edge Functions \| Vercel Docs) and add the streaming: "allow" option to your serve handler:v3v2CopyCopiedexport const config = {
 runtime: "edge",
};

const handler = serve({
 client: inngest,
 functions: \[...fns\],
 streaming: "allow",
});
For more information, check out the Streaming page.Framework: SvelteKit v3.5.0+Add the following to ./src/routes/api/inngest/+server.ts:CopyCopiedimport { functions, inngest } from '$lib/inngest';
import { serve } from 'inngest/sveltekit';

const inngestServe = serve({ client: inngest, functions });
export const GET = inngestServe.GET;
export const POST = inngestServe.POST;
export const PUT = inngestServe.PUT;
See the SvelteKit example for more information.Framework: Tanstack StartAdd the following to ./src/routes/api/inngest.ts:CopyCopiedimport { createServerFileRoute } from '@tanstack/react-start/server'

import { serve } from "inngest/edge";
import { inngest, functions } from "../../inngest";

const handler = serve({ client: inngest, functions });

export const ServerRoute = createServerFileRoute('/api/inngest').methods({
 GET: async ({ request }) => handler(request),
 POST: async ({ request }) => handler(request),
 PUT: async ({ request }) => handler(request)
})

See the Tanstack Start example for more information.Custom frameworksIf the framework that your application uses is not included in the above list of first-party supported frameworks, you can create a custom serve handler.To create your own handler, check out the example handler in our SDK's open source repository to understand how it works. Here's an example of a custom handler being created and used:CopyCopiedimport { Inngest, InngestCommHandler, type ServeHandlerOptions } from "inngest";

const serve = (options: ServeHandlerOptions) => {
 const handler = new InngestCommHandler({
 frameworkName: "edge",
 fetch: fetch.bind(globalThis),
 ...options,
 handler: (req: Request) => {
 return {
 body: () => req.json(),
 headers: (key) => req.headers.get(key),
 method: () => req.method,
 url: () => new URL(req.url, \`https://${req.headers.get("host") \|\| ""}\`),
 transformResponse: ({ body, status, headers }) => {
 return new Response(body, { status, headers });
 },
 };
 },
 });

 return handler.createHandler();
};

const inngest = new Inngest({ id: "example-edge-app" });

const fn = inngest.createFunction(
 { id: "hello-world" },
 { event: "test/hello.world" },
 () =\> "Hello, World!"
);

export default serve({ client: inngest, functions: \[fn\] });

Signing key
You'll need to assign your signing key to an INNGEST\_SIGNING\_KEY environment variable in your hosting
provider or .env file locally, which lets the SDK securely communicate with Inngest. If you can't
provide this as a signing key, you can pass it in to serve when setting up your framework. Read
the reference for more information.
Other configuration
When using serve, allow requests up to 4 MB in size. This is the maximum request size that Inngest will send to your app. Configurating maximum request size is framework-specific, so check the documentation for your framework for more information.
Reference
For more information about the serve handler, read the the reference guide, which includes:

serve() configuration options
How the serve handler works
Was this page helpful?YesNoEdit this page on GitHubPreviousLeveraging StepsNextOverview© 2025 Inngest Inc. All rights reserved.We're hiring!Star our open source repositoryJoin our Discord communityFollow us on XFollow us on Bluesky