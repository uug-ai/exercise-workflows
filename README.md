# Workflows Exercise

> [!IMPORTANT]
> **This repository is for learning and skills development only.** You must
> be 18 or older to use it. By using it, you agree to the
> [learning-use licence and disclaimer](LICENSE.md). In short:
>
> - **Keep your work private.** If you put your work online, use a
>   **private** repository. Do not use GitHub's **Fork** button, because forks
>   of a public repository are public. See
>   [How to keep your copy private](LICENSE.md#how-to-keep-your-copy-private).
> - **Hand in at [submit.uug.ai](https://submit.uug.ai)**, never in this
>   repository: issues, pull requests and forks here are public. See
>   [Hand in your work](#hand-in-your-work).
> - **UUG.AI does not take ownership of your results or modifications** and
>   is not responsible for them.
> - **Your Hub subscription is free and temporary.** When the exercise ends,
>   UUG.AI revokes it and your recordings are deleted. **Close your Hub account
>   yourself** when you are done; this deletes your account and all remaining
>   data immediately. Save anything you want to keep beforehand.
> - Everything is provided **"as is"**, without any warranty, and you use it
>   at your own risk.
>
> _Terms updated on 23 November 2026: section 7 describes handing in at
> submit.uug.ai, what is stored, who sees it and when it is deleted._

![Hub recording with a pedestrian classification](docs/images/hub-workflow-exercise-header.jpg)

## Goal of the exercise

The goal of this exercise is to help a learner understand the complete UUG
product flow: how video is captured at the edge, stored and orchestrated
through Hub, processed by a custom machine-learning stage, and enriched with
structured feedback that makes recordings searchable and filterable.

By completing the exercise, the learner should be able to:

- explain how Agent, Hub, workflows, RabbitMQ, custom processing stages, and
  workflow callbacks fit together;
- configure and run a working end-to-end workflow;
- process a Hub recording with a custom ML model;
- return markers and media metadata to Hub;
- understand how those results support timeline review, search, and filtering;
  and
- identify the contracts, runtime behavior, and operational concerns needed to
  build production features at UUG.

This is a guided but deliberately open-ended exercise. The repository already
contains a working person-detection example; the learner should first configure
it and verify the complete flow before changing it. The example is a starting
point, not the final assignment.

Once the baseline works, learners can adapt the processing logic to a use case
of their choice. For example, they might:

- count people in a recording;
- add a counting line and report how many people cross it;
- detect cars or another object class;
- identify a domain-specific event; or
- produce different markers and searchable recording metadata.

The important outcome is not one particular model. It is understanding how to
integrate custom computer-vision logic into the UUG platform and
feed useful, structured results back into Hub.

## Working reference implementation

The included Go stage demonstrates the complete flow:

![The flow in five steps: the Agent uploads a recording to Hub; Hub's forwarder stage sends an invocation with a signed URL to your RabbitMQ queue; the queue delivers the job to your Go worker, which runs YOLO11n person detection; the worker calls Hub back with the result; Hub resolves the stage and adds a timeline marker and description, or leaves the recording unchanged when no person is found](docs/images/workflow-flow.svg)

1. The Agent records on motion and uploads the recording to Hub.
2. The workflow's forwarder stage publishes an invocation with a signed download
   URL to your RabbitMQ queue.
3. Your Go worker consumes the job, downloads the video and runs YOLO11n person
   detection.
4. The worker posts the analysis result back to Hub, authenticated with your
   access token.
5. Hub resolves the stage. A detected person adds a timeline marker and a
   recording description; otherwise the recording stays unchanged.

The implementation is ready to run once the Agent, workflow designer, forwarder
destination, recording interval, and Hub callback credentials are configured.

The picture is drawn with [Draw](https://draw.uug.ai), the architecture tool
behind the diagrams on learn.uug.ai. [Open it in Draw](https://draw.uug.ai/#diagram=eyJncm91cHMiOlt7ImlkIjoiZWRnZSIsImxhYmVsIjoiRWRnZSIsIngiOjAsInkiOjIwLCJ3IjozMDAsImgiOjQyMH0seyJpZCI6Imh1YiIsImxhYmVsIjoiSHViIiwieCI6NDQwLCJ5IjoyMCwidyI6MzIwLCJoIjo2NjB9LHsiaWQiOiJ5b3VycyIsImxhYmVsIjoiWW91ciBicm9rZXIgYW5kIHdvcmtlciIsIngiOjg0MCwieSI6MjAsInciOjMyMCwiaCI6NjYwfV0sIm5vZGVzIjpbeyJpZCI6ImNhbWVyYSIsImtpbmQiOiJjYW1lcmEiLCJncm91cElkIjoiZWRnZSIsIngiOjUwLCJ5Ijo4MCwidyI6MjAwLCJoIjoxMjAsImhlYWRlciI6IkNBTUVSQSIsInRpdGxlIjoiQ2FtZXJhIiwic3VidGl0bGUiOiJSVFNQOi8vIn0seyJpZCI6ImFnZW50Iiwia2luZCI6ImFnZW50IiwiZ3JvdXBJZCI6ImVkZ2UiLCJ4Ijo0MCwieSI6MjYwLCJ3IjoyMjAsImgiOjE0MCwiaGVhZGVyIjoiQUdFTlQiLCJ0aXRsZSI6IkFnZW50Iiwic3VidGl0bGUiOiJSZWNvcmRzIG9uIG1vdGlvbiIsImJhZGdlcyI6WyJkb2NrZXIiLCJrdWJlcm5ldGVzIl19LHsiaWQiOiJodWIiLCJraW5kIjoiaHViIiwiZ3JvdXBJZCI6Imh1YiIsIngiOjQ4MCwieSI6MjYwLCJ3IjoyNDAsImgiOjE1MCwiaGVhZGVyIjoiSFVCIiwidGl0bGUiOiJIdWIiLCJzdWJ0aXRsZSI6IldvcmtmbG93IHdpdGggYSBmb3J3YXJkZXIgc3RhZ2UiLCJiYWRnZXMiOlsia3ViZXJuZXRlcyJdfSx7ImlkIjoicmVjb3JkaW5nIiwia2luZCI6ImRlZmF1bHQiLCJncm91cElkIjoiaHViIiwieCI6NDgwLCJ5Ijo1MjAsInciOjI0MCwiaCI6MTIwLCJoZWFkZXIiOiJSRUNPUkRJTkciLCJ0aXRsZSI6Ik1hcmtlciArIGRlc2NyaXB0aW9uIiwic3VidGl0bGUiOiJVbmNoYW5nZWQgd2hlbiBubyBwZXJzb24gaXMgZm91bmQifSx7ImlkIjoicXVldWUiLCJraW5kIjoiYW1xcCIsImdyb3VwSWQiOiJ5b3VycyIsIngiOjg4MCwieSI6ODAsInciOjI0MCwiaCI6MTMwLCJoZWFkZXIiOiJSQUJCSVRNUSIsInRpdGxlIjoiUmFiYml0TVEiLCJzdWJ0aXRsZSI6IllvdXIgZGVzdGluYXRpb24gcXVldWUifSx7ImlkIjoid29ya2VyIiwia2luZCI6ImRldGVjdGlvbiIsImdyb3VwSWQiOiJ5b3VycyIsIngiOjg4MCwieSI6NDQwLCJ3IjoyNDAsImgiOjE0MCwiaGVhZGVyIjoiU1RBR0UiLCJ0aXRsZSI6IkdvIHdvcmtlciIsInN1YnRpdGxlIjoiWU9MTzExbiBwZXJzb24gZGV0ZWN0aW9uIn1dLCJjb25uZWN0aW9ucyI6W3siZnJvbSI6ImNhbWVyYSIsInRvIjoiYWdlbnQiLCJmcm9tU2lkZSI6ImJvdHRvbSIsInRvU2lkZSI6InRvcCJ9LHsiZnJvbSI6ImFnZW50IiwidG8iOiJodWIiLCJmcm9tU2lkZSI6InJpZ2h0IiwidG9TaWRlIjoibGVmdCIsImtpbmQiOiJzb2xpZCIsImxhYmVsIjoiMSDCtyBVcGxvYWQgcmVjb3JkaW5nIn0seyJmcm9tIjoiaHViIiwidG8iOiJxdWV1ZSIsImZyb21TaWRlIjoidG9wIiwidG9TaWRlIjoibGVmdCIsImtpbmQiOiJzb2xpZCIsImxhYmVsIjoiMiDCtyBJbnZvY2F0aW9uICsgc2lnbmVkIFVSTCJ9LHsiZnJvbSI6InF1ZXVlIiwidG8iOiJ3b3JrZXIiLCJmcm9tU2lkZSI6ImJvdHRvbSIsInRvU2lkZSI6InRvcCIsImtpbmQiOiJzb2xpZCIsImxhYmVsIjoiMyDCtyBEZWxpdmVyIGpvYiJ9LHsiZnJvbSI6IndvcmtlciIsInRvIjoiaHViIiwiZnJvbVNpZGUiOiJsZWZ0IiwidG9TaWRlIjoicmlnaHQiLCJraW5kIjoic29saWQiLCJsYWJlbCI6IjQgwrcgQ2FsbGJhY2sgd2l0aCByZXN1bHQifSx7ImZyb20iOiJodWIiLCJ0byI6InJlY29yZGluZyIsImZyb21TaWRlIjoiYm90dG9tIiwidG9TaWRlIjoidG9wIiwia2luZCI6InNvbGlkIiwibGFiZWwiOiI1IMK3IFJlc29sdmUgdGhlIHN0YWdlIn1dfQ) to edit a copy,
or change [docs/diagrams/workflow-flow.json](docs/diagrams/workflow-flow.json)
and re-render it as described in the [addendum](ADDENDUM.md#diagrams).

## Prerequisites

- A private copy of this repository (see
  [How to keep your copy private](LICENSE.md#how-to-keep-your-copy-private))
- Docker
- VS Code with the Dev Containers extension
- A Hub owner account for creating an access token, and permission to create
  workflows in the organisation/project containing your Agent (see Step 1)
- An active Hub plan assigned by your tutor
- An Agent public access key and private key provided by your tutor in Step 1
- An H.264 or H.265 RTSP camera stream. The demo stream
  `rtsp://fake.kerberos.io:8554/stream` is provided as a common baseline; your
  own camera or recordings work too (see
  [Use your own camera or recordings](#use-your-own-camera-or-recordings)).
- A Hub deployment with the workflow designer and `forwarder` block enabled
- A RabbitMQ destination reachable by both the Hub forwarder and your
  development container, with credentials for each and permission to use the
  learner-specific destination queues described in Step 3
- A publicly reachable HTTPS Hub API configured as the forwarder's callback base URL.
  The exercise Hub (`https://api.cloud.kerberos.io`) already has this
  configured; you do not need to set or request anything.
- A Hub token with the `workflow-runs.update` scope (created in Step 4)

The dev container supports `amd64` and `arm64`. It installs Go, OpenCV, ONNX
Runtime, and the checksum-verified YOLO11n model.

## 0. Join the UUG Slack

1. Open [join.uug.ai](https://join.uug.ai) and join the UUG Slack
   workspace. If you are already a member, continue with your existing account.
2. Open the **#general** channel and post a short message saying that you want
   to start the Workflows exercise and need the tutor handoff.
   Do not post credentials, tokens, passwords, private keys, or account details
   in the channel.
3. Wait for a UUG team member or tutor to contact you in a direct
   message. Continue the account-identification and access conversation in that
   DM. Secrets must still be sent only through the private method approved by
   your tutor.

The public channel message is only a request for contact. The team uses the DM
to identify you and coordinate the missing exercise information.

## 1. Create your Hub account and request a plan

1. Open [app.kerberos.io](https://app.kerberos.io), create a Hub account, and
   sign in. Complete email verification if prompted. Registration creates
   your organisation and a default project; use these for the exercise.
   No separate organisation/project assignment from the tutor is required.
2. Contact your tutor using the email address you registered with and request
   a **valid Hub plan for the exercise** and the **RabbitMQ destination
   details** needed in Step 3. The tutor needs to identify your account; do
   not send your account password.
3. The tutor will **assign the plan to your account** and **generate the
   credentials** needed to connect your Agent. Wait for the tutor to confirm
   that your plan is active and provide the credentials before continuing.
4. Confirm that you have:
   - the Hub API URI: `https://api.cloud.kerberos.io`; and
   - the Agent public access key and private key.
5. Sign in again or refresh Hub after the tutor activates your plan, and
   select your organisation and the default project created during registration.
6. **Create your own site before connecting the Agent:**
   - Open **Sites** (`/sites`) and select **Add Site**.
   - Enter a unique name such as `Your name - exercise`, a description, an
     address selected from the address suggestions, and badge initials.
     Choose a badge colour or keep the default. Leave device/group assignments
     and Vault settings unset for now.
   - Select **Add Site** to save, then open your new site.
   - In its **Overview**, copy the **Site ID**. You can also get it from the
     site detail URL: `https://app.kerberos.io/sites/<site-id>`.
     Copy only the ID, not the site name or the full URL.

If **Add Site** is unavailable, ask your tutor to confirm your owner/admin
permissions in the selected organisation/project. The site is created by you,
not assigned by the tutor; you will use its ID in Step 2.

**Creating an account alone is not enough to start the exercise.** If the plan
or credentials are missing, contact your tutor before proceeding to Step 2.
Receive credentials through the tutor's approved private channel, and keep
them out of Git, screenshots, and logs.

The Agent keys are separate from your Hub account password, the RabbitMQ
credentials used in Step 3, and the scoped callback token you create yourself
in Step 4. Obtain the RabbitMQ destination details from your tutor before
configuring the forwarder; assigning a Hub plan does not configure that
external destination automatically.

### Tutor handoff

Some required information is intentionally not stored in this repository.
Before continuing to Step 2, return to your tutor DM if you are missing any of
the following:

- confirmation that your Hub plan is active;
- your Agent public access key and private key;
- the RabbitMQ host, port, virtual host, TLS mode, username, and password;
- confirmation that the RabbitMQ account may declare, publish to, and consume
  from your learner-specific queues; or
- access to the workflow designer and `forwarder` block.

Provide the email address used for your Hub account in the DM so the tutor can
identify it. Never send your Hub password, access token, Agent private key, or
RabbitMQ password in **#general**. Wait for the missing information or access
to be confirmed instead of guessing values or copying another learner's
configuration.

## 2. Connect an Agent

After your tutor confirms access is ready, start the Agent locally, then
configure its Hub connection through the **Agent UI**. In Hub,
**Devices → Add Agent** provides connection guidance. Keep the keys and the
Site ID from Step 1 ready for the UI setup below; do not pass Hub credentials
through Docker environment variables.

Start an Agent after replacing the placeholders:

```bash
docker run -d --name introduction-agent --restart unless-stopped \
  -p 8080:80 \
  -e AGENT_NAME=introduction-agent \
  -e AGENT_KEY=introduction-agent-<your-name> \
  -e AGENT_CAPTURE_IPCAMERA_RTSP='rtsp://fake.kerberos.io:8554/stream' \
  kerberos/agent:latest
```

Replace `<your-name>` to give the Agent a unique `AGENT_KEY`; Hub uses it as
the stable device identity. This command configures the demo camera (see
[below](#use-your-own-camera-or-recordings) to use another source), but does
not yet connect the Agent to Hub or choose the recording behavior. Configure
motion-based recording and its ROI in the Agent UI below.

Open [http://localhost:8080](http://localhost:8080). The default local Agent
credentials are `root` / `root`; change them before exposing the UI outside
your machine.

### Use your own camera or recordings

The demo stream is a base that gives everyone a working video source from the
start; it is not a requirement. You are free to use whichever source suits
your solution, for example:

- **Your own IP camera:** set `AGENT_CAPTURE_IPCAMERA_RTSP` to the camera's
  H.264 or H.265 RTSP URL. See the
  [camera connection tutorial](https://doc.kerberos.io/tutorials/agent/connect-any-camera/).
- **Your own recordings:** publish a video file as an RTSP stream (for
  example with `ffmpeg` and an RTSP server such as MediaMTX) and point the
  Agent at that stream.

Whichever source you choose, recordings still reach Hub through your Agent,
because the workflow is triggered by Agent recordings. The remaining steps
are unchanged: pick footage with relevant activity for your model (people, for
the baseline person detector) and draw the ROI over your own scene. Only use
footage you are allowed to share, and keep identifiable people out of
screenshots and Git.

### Connect to Hub through the Agent UI

Explore the Agent's **Dashboard**, **Recordings**, and **Settings** pages
before configuring cloud persistence. Enter the Hub keys only in the Agent
frontend, not in the Docker command or the worker's `.env` file.

1. Open **Settings → Persistence** in the local Agent UI.
2. In the **Hub** section, enter:

   | Field | Value |
   | --- | --- |
   | **Hub API URL** | `https://api.cloud.kerberos.io` |
   | **Public key** | Your tutor-provided Agent public access key |
   | **Private key** | Your tutor-provided Agent private key |
   | **Site** | The Site ID copied from your own site's Overview in Step 1, not its name or URL |

3. Select **Verify Connection** in the **Hub** section. Confirm it succeeds,
   then select that section's **Save**. If verification fails, resolve the
   reported error before continuing.
4. In the **Persistence** section on the same page, open **Select a persistence**
   and choose **Kerberos Hub**. Confirm **Region** matches a media storage
   region listed in **Hub → Plans & integrations**.
5. Select **Verify Connection** in the **Persistence** section, confirm it
   succeeds, and select that section's **Save** as well. Both the Hub connection
   and the recording persistence settings must be saved.
6. Reload **Settings → Persistence** and confirm that the Hub API URL, Site ID,
   selected provider, and region persist. Keep keys masked and out of
   screenshots, logs, and Git.

### Configure motion-based recording and a region of interest (ROI)

Before verifying recordings, configure motion-based recording in the **local
Agent UI**:

1. Open **Settings**, find the **Recording** section, turn **Continuous
   recording** off, and save. This makes recording depend on detected motion.
2. Confirm that the camera preview shows the demo stream or your own source.
3. Open **Settings → Conditions → Region Of Interest** and wait for the camera
   snapshot to load.
4. Select **Rectangular box (R)** and drag a region covering the scene.
   For the baseline, cover almost the whole image, starting slightly inside
   its edges, so relevant activity is not excluded.
5. Select **Save** in the ROI section.
6. Reload the settings page and confirm that continuous recording remains off
   and the saved region is still drawn over the snapshot.

The ROI defines where the Agent checks for motion and now determines whether a
recording starts. It is not a person-detection filter: the exercise's YOLO
stage still analyzes the complete downloaded video, not just the ROI. Keep
other recording conditions permissive and ensure the stream has visible
activity inside the saved region.

### Verify capture and upload

Verify that:

1. the camera preview works
2. continuous recording remains off and the ROI remains visible after
   reopening the Agent settings
3. motion inside the ROI creates a playable clip in the Agent's local
   **Recordings** page
4. the Hub connection and Kerberos Hub persistence settings are saved in the
   Agent UI and both connection checks succeed
5. the Agent appears online in Hub and belongs to the site you created
6. that motion-triggered recording is playable in Hub

An online Agent alone does not prove that capture or upload works. If Hub shows
no recordings, check for a playable clip in the Agent's local **Recordings**
page, then confirm that activity occurs inside the saved ROI and inspect the
remaining recording conditions, cloud settings, and capture/upload errors.
See [Agent recording troubleshooting](ADDENDUM.md#troubleshooting).

See the
[Agent installation tutorial](https://doc.kerberos.io/tutorials/agent/install/)
and
[camera connection tutorial](https://doc.kerberos.io/tutorials/agent/connect-any-camera/)
for additional setup options.

## 3. Design the workflow in Hub

### Create and connect the blocks

1. Select the organisation/project containing your Agent and open **Workflows**.
2. Select **Add Workflow**, give it a name such as `Person detection exercise`,
   and add a short description. Leave it **Disabled** while configuring it.
3. The new canvas already contains the **Recording classified** start block.
   Keep its start mode **Automatic** so classified recordings can start the
   workflow.
4. Drag **Forward to my system** from **Blocks** onto the canvas to the right
   of the start block. Its display name is deployment-configurable; the
   operation must be `forwarder`.
5. Drag from the start block's right-hand output port to the forwarder block's
   left-hand input port. The connection determines execution order; placing
   blocks next to each other does not connect them.
6. Select the connection's **Start when...** trigger badge, not the forwarder
   block, to configure the automatic trigger. Expand **Which recordings** and
   use **Camera** to select only your exercise Agent. Leave **Site**,
   **Camera group**, and **Objects in recording** unset. Keep optional
   **Activity**, **Camera details**, and **Extra conditions** filters unset,
   and use **Active hours → Always** for the schedule.

Device selection and scheduling belong to the connection leaving an automatic
start block. Leaving the device selection empty includes every device in scope.
Do not add a `person` classification filter for the baseline: the exercise's
own YOLO model should analyze both person and no-person recordings.

![Hub designer with Recording classified connected to Forward to my system](docs/images/hub-workflow-designer.png)

*The live Hub designer with an unsaved example. Connect the two ports before
configuring the trigger.*

![The trigger's Which recordings section with Camera, Site, Camera group, and Objects in recording selectors](docs/images/hub-workflow-trigger.png)

*Choose your own Agent under Camera. The screenshot intentionally leaves camera
selection empty so no account-specific device names are published.*

For a compact overview of the configuration, see the
[illustrated workflow guide](docs/images/workflow-designer.svg).

### Configure the forwarder destination

Select **Forward to my system** to open its settings. Custom workflows use
their own RabbitMQ destination; shared deployment integrations are reserved
for global workflows. Enter your destination details explicitly rather than
relying on the deployment's broker or credentials.

**Ask your tutor for the RabbitMQ information before filling in these settings:**

- **Host** (broker hostname) and **Port**
- the **Virtual host** and learner queue naming rule
- **Username** and **Password** for the forwarder
- whether **Use TLS** must be enabled
- the worker's consumer credentials, if different from the forwarder's
- whether the forwarder is allowed to declare destination queues

Receive passwords through the tutor's approved private channel. Do not use
your Hub account password or Agent keys as RabbitMQ credentials.

Create your own queue names before configuring the block. Choose a short,
unique, lowercase username containing only letters, numbers, and hyphens, then
use:

- `${username}-forward-queue` for the destination queue; and
- `${username}-forward-dead-letter-queue` for the dead-letter queue.

For example, the username `alex` produces `alex-forward-queue` and
`alex-forward-dead-letter-queue`. Replace `${username}` with your chosen value;
do not enter the braces or use the shared RabbitMQ login name. Use the same
queue names throughout the exercise.

**Fill in the highlighted fields:** **Host** (your RabbitMQ hostname), **Port**,
**Queue**, **Username**, and **Password** are required before enabling the
workflow. Use the destination broker values supplied by your tutor; the
illustration uses placeholders, not credentials to copy. Confirm **Virtual
host** too: use `/` only if the tutor confirms that it is your assigned
virtual host.

| Forwarder setting | Exercise setting | Corresponding worker setting |
| --- | --- | --- |
| **Provider** | **RabbitMQ** (`broker=rabbitmq`) | The worker consumes RabbitMQ |
| **Completion mode** | **Wait for result** (`mode=callback`), not **Complete after delivery** | `RESULT_MODE=http` for the final run |
| **Host**, **Port** | Destination broker hostname and port, e.g. `broker.example.com`, `5671` | `RABBITMQ_HOST=broker.example.com:5671` |
| **Queue** | Your unique queue, e.g. `alex-forward-queue` | `STAGE_QUEUE=alex-forward-queue` |
| **Virtual host** | Destination virtual host, commonly `/`; blank uses `/`, not the deployment virtual host | `RABBITMQ_VHOST=/` |
| **Use TLS** | Enabled outside an approved trusted local network | `RABBITMQ_SCHEME=amqps` |
| **Declare destination queues** | Enabled for this exercise | The worker never declares queues |
| **Destination dead-letter queue** | Your matching unique queue, e.g. `alex-forward-dead-letter-queue` | No matching worker setting |
| **Username**, **Password** | Forwarder credentials supplied by your tutor | `RABBITMQ_USERNAME`, `RABBITMQ_PASSWORD`: worker credentials supplied by your tutor |

![Forwarder Delivery settings with RabbitMQ selected, Wait for result enabled, and Maximum retries set to 5](docs/images/hub-workflow-forwarder.png)

*Wait for result is the UI label for callback mode. No destination credentials
are shown.*

The **Completion mode** field always shows the help text "Callback requires a
deployment-configured Hub callback URL." This describes the option; it is not
a warning. The exercise Hub already provides that URL. Each message the
forwarder publishes in **Wait for result** mode contains a `callback` block
whose `url` is `https://api.cloud.kerberos.io/workflows/runs/<runId>`; your
worker posts the result there.

The forwarder and worker must use the same broker, queue, virtual host, and TLS
configuration. They can use separate publisher and consumer credentials.
Keep **Maximum retries** at `5`. Enable **Declare destination queues** and set
**Destination dead-letter queue** to your
`${username}-forward-dead-letter-queue`; the worker does not create queues. Do
not use Hub's internal queues or put your Hub access token in the forwarder
settings. Use TLS outside an approved trusted local network, and do not disable
certificate validation.

Select **Create workflow** to save the disabled draft. No downstream block is
needed: returning the result to Hub completes this single-stage workflow.
Enable it and select **Save changes** only when the worker is configured and
you are ready to test in Step 7.

If the block is missing or your workflow is read-only, ask your tutor before
continuing. Deployment and broker details are in the
[addendum](ADDENDUM.md#forwarder-configuration-details).

## 4. Create the Hub access token

The callback token is separate from your Agent keys and RabbitMQ credentials.
Create it for the owner whose organisation/project contains the workflow and
recording.

1. Open your Hub **Profile** page (`/profile`) and select **Access tokens**
   (`/profile?tab=access-tokens`).
   This section is currently shown for owner accounts. If it is absent, have
   the appropriate owner create a narrowly scoped token for the exercise.
2. Select **Generate access token**.
3. In **Details**, enter a name such as `person-detection-exercise` (at least
   three characters) and a description such as `Return person-detection workflow results`.
   Both are required.
4. In **Expiry**, choose a short lifetime that covers the exercise, such as
   **24 hours**, or select an exact expiry date.
5. In **Permissions**, select the **`workflow-runs`** area and check only
   **`update`**. Confirm that **Assigned permissions** contains exactly
   **`workflow-runs.update`**. Do not select all permissions.
6. Select **Generate** and copy the token from the success dialog before closing
   it. Store it privately; treat it as a secret.

![Access-token guide showing the Details, Expiry, and Permissions tabs, the single workflow-runs.update permission, and removal of the Bearer prefix for the worker](docs/images/access-token.svg)

The dialog's copy control includes the `Bearer ` prefix for use in an HTTP
Authorization header. **Remove that prefix** when setting
`WORKFLOW_BEARER_TOKEN`: the exercise worker adds it itself. In your ignored
`.env` file, use only the raw token. The illustrated guide above summarizes
that distinction:

```dotenv
WORKFLOW_BEARER_TOKEN='<raw-token-without-Bearer-prefix>'
```

The permission is plural: `workflow-runs.update`, not `workflow-run.update`.
The token must belong to the correct tenant, be unexpired, and authorize the
run being completed. Do not put it in the workflow settings, commit it, or
include it in screenshots. Delete the exercise token from **Access tokens**
when finished; if it is exposed, revoke or rotate it before continuing.

## 5. Open the development environment

Open this repository as the VS Code folder and run:

**Dev Containers: Rebuild and Reopen in Container**

Use **Rebuild**, not only **Reopen**, after pulling changes to the
[dev-container Dockerfile](.devcontainer/Dockerfile). The container installs
the Go dependencies, video-decoding libraries, and YOLO model needed for the
exercise.

The container does not start an Agent, RabbitMQ, or a background worker. Run
the Agent on the Docker host and start the worker explicitly.

## 6. Configure the stage

Copy the example environment file:

```bash
cp .env.example .env
```

The `.env` file is ignored by Git. Never commit it or include its values in
logs, screenshots, or support messages.

### Quote credentials safely

Keep credential values inside single quotes, as in the example file. Replace
these placeholders with your own values:

```dotenv
RABBITMQ_USERNAME='your-consumer-username'
RABBITMQ_PASSWORD='your password with $ # and spaces'
WORKFLOW_BEARER_TOKEN='your-raw-Hub-token'
```

Single quotes preserve dollar signs, spaces, and `#` in credential values.
Keep `.env` to assignments and comments. If a credential contains a literal
single quote, use the [safe CLI alternative](ADDENDUM.md#command-line-http-callback)
instead of changing its value.

| Variable | Description |
| --- | --- |
| `RABBITMQ_SCHEME` | `amqps` for TLS; use `amqp` only on an approved trusted network |
| `RABBITMQ_HOST` | Broker hostname and port |
| `RABBITMQ_USERNAME`, `RABBITMQ_PASSWORD` | Broker credentials |
| `RABBITMQ_VHOST` | Assigned virtual host, commonly `/` |
| `STAGE_QUEUE` | Your `${username}-forward-queue`, which receives workflow invocations |
| `MARKER_START_TIMESTAMP` | Optional Unix-seconds override; leave empty to use each recording's timestamp from the Agent filename in `media.key` |
| `MARKER_DURATION_SECONDS` | Marker interval in seconds; `1..3600`, default `30` |
| `RESULT_MODE` | Set to `http` to submit the result to Hub |
| `WORKFLOW_BEARER_TOKEN` | Raw Hub token with `workflow-runs.update`, without the `Bearer ` prefix; required in HTTP mode |

Leave the other example settings unchanged for the baseline. Their meanings
are documented in the [addendum](ADDENDUM.md#advanced-stage-settings).

### Verify the recording timestamp and marker interval

Leave `MARKER_START_TIMESTAMP` empty for the baseline. The worker resolves the
start separately for each invocation from the timestamp at the start of the
recording's filename in `media.key`. Two filename forms are recognised:

| Filename form | Example `media.key` | Marker start |
| --- | --- | --- |
| Dated key: Unix **milliseconds**, `-`, device key | `owner/2026/11/10/1794271439878-HKGGAUYW12OZD3Z1IN5Y01N258OHZ5.mp4` | `1794271439` |
| Older Agent key: Unix **seconds**, `_`, capture details | `owner/1700000000_3-756_camera_0-0-0-0_0_30000.mp4` | `1700000000` |

Current Agents upload recordings under dated keys; the worker converts the
milliseconds to whole seconds.

The current invocation contract carries `media.key` and `media.signedUrl`,
but no structured `startTimestamp` field. A nonstandard filename without a
valid timestamp prefix requires an explicit override; the worker reports an
error instead of using the current time.

Use one known, playable recording from your exercise Agent:

1. Open that recording's detail page in Hub.
2. Open your browser's developer tools, select **Network**, and filter to
   **Fetch/XHR**. Reload the recording detail page if necessary.
3. Select the successful `GET /media/<recording-id>` request. In **Response**,
   expand `data.media` and check **`startTimestamp`** against the timestamp
   prefix in **`videoFile`**. `startTimestamp` is Unix **seconds**; a dated
   `videoFile` prefix is milliseconds, so it matches the first ten digits. Note `videoFile` so you can match the recording to the
   invocation's `media.key`.
4. Set `MARKER_DURATION_SECONDS` to a whole-second interval within the clip
   (`1..3600`); shorten the default `30` for shorter clips. Leave
   `MARKER_START_TIMESTAMP` empty unless you need the override described below.

Use your existing Hub browser login to inspect this response; the worker's
callback token does not need additional read permissions. Do not copy or
share request headers or signed URLs from developer tools.

For a nonstandard key, set `MARKER_START_TIMESTAMP` in `.env` to that exact
recording's `data.media.startTimestamp`. An explicit value overrides the
filename timestamp for every delivery in that worker process, so use it only
with an isolated matching recording and clear it before processing other
recordings. Do not use the response envelope's `metadata.timestamp`, the
workflow run's **Started** time, the current time, or a synthetic example
timestamp for a live callback.

Restart the worker after changing `.env` so the new values are loaded. The
marker begins at the recording start, not the first detection; this example
does not yet derive entry and exit timestamps from a person track.

## 7. Run the stage

### Prepare the destination queue

Use the unique `${username}-forward-queue` configured in Step 3. This lets
multiple learners run concurrently without consuming each other's messages.
Keep the workflow disabled until configuration and the callback token are ready.
Choose the startup order that matches your broker:

- **Queues already exist:** have the administrator confirm both the destination
  and destination dead-letter queue exist in the correct virtual host, with
  compatible settings and permissions. Enable and save the workflow and
  trigger one test recording. Leave the worker stopped for now.
- **New queues, Declare destination queues enabled:** enable and save the
  workflow and trigger one test recording first. The forwarder creates the
  queues and publishes the invocation; it can wait there without a consumer.
  Confirm the queues exist before starting the worker.
- **New queues, Declare destination queues disabled:** have the administrator
  provision both queues first, then follow the existing-queues path. Starting
  the worker or saving the workflow will not create them.

For the single-recording baseline, pause further capture after the test clip
has arrived. If you started the example Agent in Step 2, run
`docker stop introduction-agent` **on the Docker host** to pause that example
container temporarily. Do not stop an unrelated or production Agent.

Open your workflow's **View runs** in Hub and find the run for the test clip.
Note its **Run ID**. The run stays **Running** after `forwarderDispatched`:
in **Wait for result** mode Hub waits for your worker's callback, so this is
expected while the worker is stopped. Open that recording in Hub and verify its filename
timestamp and marker interval using Step 6. Keep `MARKER_START_TIMESTAMP` empty
for an Agent-generated key.

Before starting the worker, confirm that your queue contains only this test
invocation and that `STAGE_QUEUE` exactly matches the queue configured in the
forwarder. If other recordings have queued, do not assume `-once` will select
your chosen recording: arrange an isolated test delivery before continuing.
Do not trigger another recording merely to start the worker.

### HTTP callback

Before starting, confirm the queue contains only that test invocation, its
signed media URL is still valid, and its filename timestamp matches the
recording. If using `MARKER_START_TIMESTAMP`, confirm the override matches it
instead. Set `WORKFLOW_BEARER_TOKEN` to the raw token from Step 4 and
`RESULT_MODE=http` in `.env`.

In VS Code, open **Run and Debug**, select **Stage: HTTP callback (one-shot)**,
and start it. This profile is defined in [.vscode/launch.json](.vscode/launch.json); it
sets `RESULT_MODE=http` and `-once`, then exits after one acknowledged delivery.
The profile reads `.env` afresh when you start it. The
[command-line equivalent](ADDENDUM.md#command-line-http-callback) is optional.

The worker receives the invocation, downloads the recording, runs YOLO11n,
and submits its analysis result to Hub. Confirm the logged `runId` matches the
run you noted in Hub, the logged `media.key` matches the recording's `videoFile`,
and the callback succeeds before moving to Hub verification. A `2xx` alone
does not prove the marker timestamp was correct.

### Continuous HTTP callbacks

For ongoing processing on your dedicated exercise queue, select **Stage: HTTP
callback** instead. It sets `RESULT_MODE=http` without `-once`, so after each
successful callback and acknowledgement the worker waits for another invocation.
Leave `MARKER_START_TIMESTAMP` empty so every recording uses its own timestamp,
and choose a marker duration that fits the recordings being processed.

Use VS Code's **Stop** button to stop the worker. Processing errors or a closed
RabbitMQ connection also stop it; investigate the logged error before restarting.
This profile does not automatically reconnect. Keep the one-shot profile for
the isolated baseline checks below.

## 8. Verify the result in Hub

1. Open **Workflows**, find your workflow, and select **View runs**, or open
   **Runs** and filter to it.
2. Open the run for your test recording. Confirm that the `forwarder` stage
   resolves after the worker's callback succeeds, rather than immediately after
   queue delivery.
3. Open the recording in Hub. For a clip containing a person, verify that the
   `person detected` marker appears at your configured interval and that the
   recording description contains the YOLO detection summary.

   ![Hub recording detail showing the person detected workflow marker](docs/images/hub-workflow-result-marker.png)

   *The completed workflow adds a `person detected` marker over the configured
   recording interval.*

   ![Hub recording description containing the YOLO detection summary](docs/images/hub-workflow-result-description.png)

   *The media patch stores the deterministic YOLO summary in the recording
   description.*

4. Repeat queue preparation, timestamp verification, and one-shot callback
   with a recording without a person. To resume the example Agent, run
   `docker start introduction-agent` on the Docker host, then pause it again
   after the next test clip. The run should finish, but no marker or
   recording-description change should be created by this stage.

If the signed media URL or callback run is no longer valid, arrange a fresh
test run and repeat queue isolation and timestamp verification before
posting. Leave `MARKER_START_TIMESTAMP` empty so different recordings use their
own timestamps; do not reuse a fixed override for unrelated recordings.

If a step fails, consult the [troubleshooting reference](ADDENDUM.md#troubleshooting)
and discuss the evidence with your tutor before retrying.

Disable and save the exercise workflow when finished so new recordings no
longer queue work for an unattended worker. Delete the exercise access token.

## Make it your own

Once the baseline works, explain it in your own words before modifying it.
Use observations from your run and the implementation, not just the diagram:

- What does each component contribute, and why does this flow need a callback?
- What evidence shows that your result belongs to the correct recording?
- What do the person and no-person tests tell you? What do they not prove?
- Which assumptions does this example make about timing, detection, and input?

Choose a use case of your own, such as counting, line crossing, another object
class, or a domain-specific event. Define what a useful result looks like in
Hub, decide what must change, and explain your choices. Then implement and test
your extension with both a positive example and a counterexample.

[Hand in](#hand-in-your-work) your work and discuss your results with the
tutor: show the baseline and your extension, explain the trade-offs, and
identify limitations or cases where your approach could fail. The goal is your reasoning and an independently verified result,
not reproducing the reference implementation unchanged.

Useful references:

- [Custom workflow stage tutorial](https://learn.uug.ai/tutorials/hub/custom-workflow-stage/)
- [Marker contract](https://learn.uug.ai/docs/hub/workflows/ingest/blocks/marker/)
- [Production reference service](https://github.com/uug-ai/hub-loitering)

## Hand in your work

Hand in at **[submit.uug.ai](https://submit.uug.ai)**, signed in with the Hub
account you use for the exercise. Only you and UUG.AI's tutors can see what
you hand in; your tutor replies there and by email, and you can answer and add
changes until the review is finished.

1. Keep your code in a **private** repository (see
   [How to keep your copy private](LICENSE.md#how-to-keep-your-copy-private))
   and invite your tutor, or attach it as a `.zip` or `.tar.gz`.
2. On submit.uug.ai choose **Hand in** and fill in:
   - the **use case** you chose;
   - a **handoff**: what you built and why, how to run it, what works, what
     doesn't yet, and what you would do next;
   - the **workflow run or recording IDs** from Hub that show it working;
   - optionally the link to your private repository and files (up to 10, 25
     MiB each: `.zip`, `.tar.gz`, `.pdf`, `.md`, `.txt`, `.png`, `.jpg`; link
     videos in the text).
3. Check that nothing you hand in contains credentials. Archives with a `.env`
   file (other than `.env.example`), and text with a private key or a RabbitMQ
   URL with a password, are refused.

**Never** hand in by opening an issue or pull request in this repository, and
never fork it: everything here is public, so other learners would see your
work. What is stored and for how long is in
[section 7 of the terms](LICENSE.md#7-handing-in-your-work): a hand-in is
deleted 180 days after the review ends, or as soon as you delete it.

If submit.uug.ai can't be reached, send the link to your private repository
and your handoff in your tutor DM instead.

## Completion checklist

- [ ] UUG Slack is joined through `https://join.uug.ai`, the tutor handoff was requested in **#general**, and the conversation continued in a DM.
- [ ] Hub account is created and the tutor has assigned an active exercise plan.
- [ ] Tutor-provided Agent credentials are available, and the default organisation/project created during registration is selected.
- [ ] Tutor-provided RabbitMQ connection details, credentials, and queue declaration permission are available.
- [ ] Own site is created in the exercise organisation/project, and its Site ID is entered in the Agent UI's Hub settings.
- [ ] Hub API URL, Agent keys, and Kerberos Hub persistence are configured and saved through **Settings → Persistence**; both connection checks succeed.
- [ ] Agent camera preview works.
- [ ] Continuous recording is disabled; the Agent ROI covers the exercise scene, is saved, and persists after reloading settings.
- [ ] Motion inside the ROI creates a playable local recording.
- [ ] Agent is online in Hub.
- [ ] A recording is playable in Hub.
- [ ] Workflow connects an automatic start block to the `forwarder` block.
- [ ] The start connection selects only the exercise Agent and uses an active schedule.
- [ ] Forwarder uses the learner's `${username}-forward-queue`, matching unique dead-letter queue, and `callback` mode.
- [ ] Both destination queues exist before the worker starts consuming.
- [ ] Workflow is saved and enabled for the test.
- [ ] Dev container has been rebuilt successfully.
- [ ] Credential values are safely quoted, or supplied through a CLI-only prompt.
- [ ] The queued test invocation is isolated; its `media.key` matches the test recording's `videoFile`.
- [ ] `MARKER_START_TIMESTAMP` is empty for automatic per-recording timestamps, or its explicit override matches the test recording.
- [ ] The resolved timestamp matches `data.media.startTimestamp` in Unix seconds, and the interval fits the clip.
- [ ] Hub token has only `workflow-runs.update`; `.env` contains the raw token.
- [ ] The one-shot HTTP callback uses the test `runId` noted in Hub and returns `2xx`.
- [ ] The run's `forwarder` stage resolves in Hub.
- [ ] A person detection creates a marker and updates the recording description.
- [ ] A no-person result resolves the workflow without changing the recording.
- [ ] The baseline flow and its limitations are explained in your own words.
- [ ] Your own extension is demonstrated with test evidence and justified design choices.
- [ ] Your work is handed in at submit.uug.ai, with workflow run or recording IDs from Hub, and contains no credentials.
- [ ] Exercise workflow is disabled and the exercise token is deleted after testing.

## Optional technical reference

The [addendum](ADDENDUM.md) contains implementation details, result payload
examples, delivery/retry behavior, security details, troubleshooting, advanced
settings, and developer tests. It is reference material, not an additional
required step in the exercise.

## Help needed?

You can ask for help at any point in the UUG Slack:

- post a general question in **#general** so the community or team can help; or
- continue in a direct message with your tutor for account-specific guidance.

Never post passwords, tokens, private keys, signed URLs, or other credentials
in **#general**. Move account details to the tutor DM and use the approved
private method when a secret must be shared.
