// Seed completed sessions so existing machines exceed their service interval.
// Usage: mongosh <database> seed-due-sessions.js

const machines = db.machines
  .find({
    $or: [
      { asset_code: /^SCTEST/ },
      { asset_code: /^SCB-/ },
      { asset_code: /^VAC-/ },
      { asset_code: /^SC-/ },
      { asset_code: /^VC-/ },
      { machine_name: /\[TEST\]/ },
      { asset_code: /^(SCB-014|VAC-027)$/ },
    ],
  })
  .toArray();

if (!machines.length) {
  print("No matching machines found.");
  quit(1);
}

const operator =
  db.users.findOne({ email: /operator/i }) ||
  db.users.findOne({}) ||
  null;
if (!operator) {
  print("No user found to attach as operator.");
  quit(1);
}

let seeded = 0;
for (const m of machines) {
  const typ = m.machine_type_id ? db.machine_types.findOne({ _id: m.machine_type_id }) : null;
  const intervalH = typ && typ.service_interval_hours > 0 ? typ.service_interval_hours : 1;
  // Run slightly longer than the interval so meters mark the machine due.
  const runMinutes = Math.max(intervalH * 60 + 15, 75);

  const dep = db.machine_deployments.findOne({ _id: m._id });
  const period = dep && dep.periods && dep.periods.length ? dep.periods[dep.periods.length - 1] : null;
  let siteId = period && period.site_id ? period.site_id : null;
  let siteName = "";
  let clientId = null;
  let clientName = "";
  let deploymentId = period && period._id ? period._id : new ObjectId();
  if (siteId) {
    const site = db.sites.findOne({ _id: siteId });
    if (site) {
      siteName = site.name || "";
      clientId = site.client_id;
      const client = db.clients.findOne({ _id: clientId });
      clientName = client ? client.name : "";
    }
  }
  if (!siteId || !clientId) {
    print("Skip " + m.asset_code + ": missing deployment site/client");
    continue;
  }

  const last = db.maintenance_services.find({ machine_id: m._id }).sort({ serviced_at: -1 }).limit(1).toArray()[0];
  // Start after last service so hours accumulate toward the next due.
  const base = last && last.serviced_at ? new Date(last.serviced_at.getTime() + 60 * 1000) : new Date(Date.now() - runMinutes * 60 * 1000);
  const start = base;
  const stop = new Date(start.getTime() + runMinutes * 60 * 1000);
  const sessionId = "seed-due-" + m.asset_code + "-" + start.getTime();

  if (db.machine_sessions.findOne({ _id: sessionId })) {
    print("Exists " + sessionId);
    continue;
  }

  db.machine_sessions.insertOne({
    _id: sessionId,
    machine_id: m._id,
    machine_name: m.machine_name,
    asset_code: m.asset_code,
    operator_id: operator._id,
    site_id: siteId,
    site_name: siteName,
    client_id: clientId,
    client_name: clientName,
    machine_type_id: m.machine_type_id,
    deployment_id: deploymentId,
    started_at: start,
    stopped_at: stop,
    start_received: start,
    stop_received: stop,
    stop_event: sessionId + "-stop",
    exclusive: false,
    status: "approved",
    flags: [],
    charges: [],
    currency: "INR",
    priced: false,
    audit: [
      {
        action: "start",
        actor: operator._id,
        at: start,
        reason: "seed due demo session",
      },
      {
        action: "stop",
        actor: operator._id,
        at: stop,
        reason: "seed due demo session",
      },
    ],
    revision: NumberLong(1),
  });
  seeded++;
  print(
    "Seeded " +
      m.asset_code +
      " run " +
      runMinutes +
      "m (interval " +
      intervalH +
      "h) session " +
      sessionId
  );
}

print("Done. Seeded " + seeded + " session(s).");
