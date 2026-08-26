async function getState() {
  const res = await fetch("/api/state");
  return res.json();
}

async function postAction(path, payload) {
  const res = await fetch(path, {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify(payload || {})
  });
  if (!res.ok) {
    const body = await res.json();
    alert(body.error || "操作失败");
  }
  renderOverview();
}

function pumpLabel(pump) {
  return pump.running ? "运行中" : "已停止";
}

function valveLabel(valve) {
  return valve.id + " " + valve.position + (valve.persisted ? " 已落盘" : "");
}

async function renderOverview() {
  const state = await getState();
  const lights = document.getElementById("status-lights");
  if (lights) {
    lights.innerHTML = state.pumps.map(function (p) {
      return '<span class="light ' + (p.running ? "on" : "off") + '">' + p.name + "</span>";
    }).join("");
  }
  const overview = document.getElementById("overview");
  if (overview) {
    overview.innerHTML = [
      card("罐容剩余", state.capacity.toFixed(0) + " m3"),
      card("液位", state.level.reading.toFixed(0) + " mm"),
      card("出口压力", state.header_setpoint.toFixed(0) + " kPa"),
      card("ESD 闩锁", state.latch_active ? "激活" : "释放")
    ].join("");
  }
  const audit = document.getElementById("audit-list");
  if (audit) {
    audit.innerHTML = state.audit.slice(0, 10).map(function (entry) {
      return "<li>" + entry.kind + " " + entry.message + "</li>";
    }).join("") || "<li>暂无记录</li>";
  }
}

function card(title, value) {
  return '<div class="card"><div class="card-title">' + title + '</div><div class="card-value">' + value + "</div></div>";
}

async function renderTanks() {
  const state = await getState();
  const cards = document.getElementById("tank-cards");
  if (cards) {
    cards.innerHTML = card("主罐剩余容量", state.tank_summary.remaining.toFixed(0) + " m3") +
      card("主罐液位", state.level.reading.toFixed(0) + " mm") +
      card("偏移", state.level.offset.toFixed(0) + " mm") +
      card("基线", state.level.baseline.toFixed(0) + " mm");
  }
  const form = document.getElementById("recalibrate-form");
  if (form) {
    form.onsubmit = function (event) {
      event.preventDefault();
      const offset = parseFloat(document.getElementById("offset-input").value);
      postAction("/api/level/recalibrate", {tank_id: "tank-main", offset: offset}).then(renderTanks);
    };
  }
}

function startPump(pumpId) {
  postAction("/api/pump/start", {pump_id: pumpId});
}

function openInlet() {
  postAction("/api/inlet/open", {tank_id: "tank-main"});
}

function refillInlet() {
  postAction("/api/inlet/refill", {tank_id: "tank-main"});
}

function fillTank() {
  postAction("/api/level/fill", {tank_id: "tank-main", amount: 100});
}

function drawTank() {
  postAction("/api/level/draw", {tank_id: "tank-main", amount: 100});
}

function changeTank() {
  postAction("/api/tank/change");
}

function retryChange() {
  postAction("/api/tank/retry");
}

async function renderTransfer() {
  const state = await getState();
  const pumpStatus = document.getElementById("pump-status");
  if (pumpStatus) {
    pumpStatus.innerHTML = state.pumps.map(function (p) {
      return "<p>" + p.name + " " + pumpLabel(p) + " 设定 " + p.setpoint.toFixed(0) + " kPa</p>";
    }).join("");
  }
  const form = document.getElementById("header-form");
  if (form) {
    form.onsubmit = function (event) {
      event.preventDefault();
      const pumpId = document.getElementById("header-pump").value;
      const value = parseFloat(document.getElementById("header-value").value);
      postAction("/api/header/setpoint", {pump_id: pumpId, setpoint: value}).then(renderTransfer);
    };
  }
}

async function renderInterlock() {
  const state = await getState();
  const status = document.getElementById("interlock-status");
  if (status) {
    status.innerHTML = card("当前液位计", state.level.gauge_id) +
      card("液位计已确认", state.level.confirmed ? "是" : "否") +
      card("ESD 状态", state.esd.latched ? "闩锁" : "正常") +
      card("试验", state.esd.test_active ? "进行中" : "未进行");
  }
  const form = document.getElementById("gauge-form");
  if (form) {
    form.onsubmit = function (event) {
      event.preventDefault();
      const gauge = document.getElementById("gauge-select").value;
      postAction("/api/level/switch", {tank_id: "tank-main", gauge_id: gauge}).then(renderInterlock);
    };
  }
}

function confirmGauge() {
  postAction("/api/level/confirm", {tank_id: "tank-main"});
}

function tripEsd() {
  postAction("/api/esd/trip");
}

function retripEsd() {
  postAction("/api/esd/retrip");
}

function testEsd() {
  postAction("/api/esd/test");
}

function resetEsd() {
  postAction("/api/esd/reset");
}

async function renderAlarms() {
  const state = await getState();
  const status = document.getElementById("alarm-status");
  if (status) {
    status.innerHTML = state.inert.map(function (item) {
      return card(item.tank_id + " 氮封", item.pressure.toFixed(0) + " kPa " + (item.alarm ? "告警" : "正常"));
    }).join("");
  }
  const audit = document.getElementById("alarm-audit");
  if (audit) {
    audit.innerHTML = state.audit.slice(0, 15).map(function (entry) {
      return "<li>" + entry.kind + " " + entry.message + "</li>";
    }).join("") || "<li>暂无记录</li>";
  }
}

function alarmInert() {
  postAction("/api/inert/alarm", {tank_id: "tank-main"});
}

function clearInert() {
  postAction("/api/inert/clear", {tank_id: "tank-main"});
}

function setPressure() {
  const pressure = parseFloat(document.getElementById("pressure-input").value);
  postAction("/api/inert/pressure", {tank_id: "tank-main", pressure: pressure});
}

document.addEventListener("DOMContentLoaded", function () {
  const pressureForm = document.getElementById("pressure-form");
  if (pressureForm) {
    pressureForm.onsubmit = function (event) {
      event.preventDefault();
      setPressure();
    };
  }
});
