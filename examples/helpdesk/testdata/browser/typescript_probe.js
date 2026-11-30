async (page) => {
    const origin = new URL(page.url());
    if (origin.protocol !== "http:" || origin.hostname !== "127.0.0.1" || !origin.port) throw new Error("expected the loopback fixture");
    const app = await page.context().newPage();
    try {
        const response = await app.goto(origin.origin + "/_browser_client/", {waitUntil:"load"});
        if (response.status() !== 200) throw new Error("external client application did not load");
        return await app.evaluate(() => {
            const flow = document.documentElement.dataset.clientFlow;
            if (flow === "read") return globalThis.GoDjHelpdeskConsumer.verifyReads();
            if (flow === "write") return globalThis.GoDjHelpdeskConsumer.verifyWrites();
            throw new Error("unknown Helpdesk client fixture");
        });
    } finally {
        await app.close();
    }
}
