Quick start
Python Quick Start
This guide will teach you how to add Inngest to a FastAPI app and run an Inngest function.
💡 If you prefer to explore code instead, here are example apps in the frameworks currently supported by Inngest: FastAPI, Django, Flask, DigitalOcean Functions, and Tornado.Is your favorite framework missing here? Please open an issue on GitHub!

Create an app
⚠️ Use Python 3.10 or higher.
Create and source virtual environment:
CopyCopiedpython -m venv .venv && source .venv/bin/activate

Install dependencies:
CopyCopiedpip install fastapi inngest uvicorn

Create a FastAPI app file:
main.pyCopyCopiedfrom fastapi import FastAPI

app = FastAPI()

Add Inngest
Let's add Inngest to the app! We'll do a few things

Create an Inngest client, which is used to send events to an Inngest server.
Create an Inngest function, which receives events.
Serve the Inngest endpoint on the FastAPI app.

main.pyCopyCopiedimport logging
from fastapi import FastAPI
import inngest
import inngest.fast\_api

\# Create an Inngest client
inngest\_client = inngest.Inngest(
 app\_id="fast\_api\_example",
 logger=logging.getLogger("uvicorn"),
)

\# Create an Inngest function
@inngest\_client.create\_function(
 fn\_id="my\_function",
 # Event that triggers this function
 trigger=inngest.TriggerEvent(event="app/my\_function"),
)
async def my\_function(ctx: inngest.Context) -> str:
 ctx.logger.info(ctx.event)
 return "done"

app = FastAPI()

\# Serve the Inngest endpoint
inngest.fast\_api.serve(app, inngest\_client, \[my\_function\])

Start your app:
CopyCopied(INNGEST\_DEV=1 uvicorn main:app --reload)

💡 The INNGEST\_DEV environment variable tells the Inngest SDK to run in "dev mode". By default, the SDK will start in production mode. We made production mode opt-out for security reasons.Always set INNGEST\_DEV when you want to sync with the Dev Server. Never set INNGEST\_DEV when you want to sync with Inngest Cloud.

Run Inngest Dev Server
Inngest functions are run using an Inngest server. For this guide we'll use the Dev Server, which is a single-binary version of our Cloud offering. The Dev Server is great for local development and testing, while Cloud is for deployed apps (e.g. production).
Start the Dev Server:
npx (npm)DockerCopyCopiednpx inngest-cli@latest dev -u http://127.0.0.1:8000/api/inngest --no-discovery

After a few seconds, your app and function should now appear in the Dev Server UI:

💡 You can sync multiple apps and multiple functions within each app.

Run your function
Click the function's "Trigger" button and a run should appear in the Dev Server stream tab:
Was this page helpful?YesNoEdit this page on GitHubPreviousNode.jsNextInstall the SDK© 2025 Inngest Inc. All rights reserved.We're hiring!Star our open source repositoryJoin our Discord communityFollow us on XFollow us on Bluesky