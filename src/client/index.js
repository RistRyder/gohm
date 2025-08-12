"use strict";

const hostsTable = document.getElementById("hosts");

function initializeWebSocket() {
    const webSocket = new WebSocket("ws://localhost:1337/ws");

    webSocket.addEventListener("close", (event) => {
        //TODO: Do
    });

    webSocket.addEventListener("error", (event) => {
        //TODO: Do
    });

    webSocket.addEventListener("message", (event) => {
        updateHost(JSON.parse(event.data));
    });

    webSocket.addEventListener("open", (event) => {
        //TODO: Do
    });
}

function updateHost(statistics) {
    const averageResponseTime = `${statistics.AvgRtt / 1000000}ms`;
    const hostAddress = statistics.Addr.replace(".", "");
    const existingHostRow = hostsTable.querySelector(`#${hostAddress}`);
    const packetLoss = `${statistics.PacketLoss}%`;
    
    if (existingHostRow === null || existingHostRow === undefined) {
        const newHostRow = document.createElement("tr");
        newHostRow.id = hostAddress;

        const newHostNameCell = document.createElement("td");
        newHostNameCell.innerText = statistics.Addr;
        newHostRow.appendChild(newHostNameCell);

        const newHostPacketLossCell = document.createElement("td");
        newHostPacketLossCell.innerText = packetLoss;
        newHostRow.appendChild(newHostPacketLossCell);

        const newHostAverageResponseTimeCell = document.createElement("td");
        newHostAverageResponseTimeCell.innerText = averageResponseTime;
        newHostRow.appendChild(newHostAverageResponseTimeCell);

        hostsTable.appendChild(newHostRow);
    } else {
        const hostRowCells = existingHostRow.querySelectorAll("td");

        hostRowCells[1].innerText = packetLoss;
        hostRowCells[2].innerText = averageResponseTime;
    }
}

initializeWebSocket();
