async (page) => {
    const origin = new URL(page.url());
    if (origin.protocol !== "http:" || origin.hostname !== "127.0.0.1" || !origin.port) throw new Error("expected the loopback fixture");
    const app = await page.context().newPage();
    try {
        const response = await app.goto(origin.origin + "/_browser_client/", {waitUntil:"load"});
        if (response.status() !== 200) throw new Error("external client application did not load");
        const schedulePaths = new Set(["/api/tickets/deadline-calendar/", "/api/tickets/deadline-preview/", "/api/tickets/service-preview/"]);
        const requests = [];
        const ticketRequests = [];
        app.on("response", reply => {
            const url = new URL(reply.url());
            if (url.origin === origin.origin && schedulePaths.has(url.pathname)) {
                requests.push([reply.request().method(), url.pathname + url.search, reply.status()]);
            }
            if (url.origin === origin.origin && /^\/api\/tickets\/(?:[0-9]+\/|bulk\/|raise-priority\/)?$/.test(url.pathname)) {
                ticketRequests.push([reply.request().method(), url.pathname + url.search, reply.status()]);
            }
        });
        const result = await app.evaluate(() => {
            const flow = document.documentElement.dataset.clientFlow;
            if (flow === "read") return globalThis.GoDjHelpdeskConsumer.verifyReads();
            if (flow === "write") return globalThis.GoDjHelpdeskConsumer.verifyWrites();
            throw new Error("unknown Helpdesk client fixture");
        });
        if (Object.hasOwn(result, "schedules")) return { ...result, schedule_requests: requests };
        return { ...result, ticket_requests: ticketRequests };
    } finally {
        await app.close();
    }
}
