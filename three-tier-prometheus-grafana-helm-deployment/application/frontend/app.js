async function loadRuntime(){

    const response = await fetch("/api/runtime");
    const data = await response.json();

    document.getElementById("hostname").innerText=data.hostname;
    document.getElementById("serverip").innerText=data.server_ip;
    document.getElementById("clientip").innerText=data.client_ip;
    document.getElementById("environment").innerText=data.environment;
    document.getElementById("version").innerText=data.version;
    document.getElementById("goversion").innerText=data.go_version;
    document.getElementById("os").innerText=data.os;
    document.getElementById("arch").innerText=data.architecture;
    document.getElementById("uptime").innerText=data.uptime;
    document.getElementById("time").innerText=data.time;
    document.getElementById("count").innerText=data.request_count;

}

async function loadServers(){

    const response=await fetch("/api/servers");

    const servers=await response.json();

    let rows="";

    servers.forEach(server=>{

        rows += `
        <tr>

        <td>${server.id}</td>
        <td>${server.hostname}</td>
        <td>${server.environment}</td>
        <td>${server.owner}</td>
        <td>${server.status}</td>
        <td>${new Date(server.created_at).toLocaleString()}</td>

        <td>

        <button onclick="deleteServer(${server.id})">

        Delete

        </button>

        </td>

        </tr>
        `;

    });

    document.getElementById("serverTable").innerHTML=rows;

}

async function addServer(){

    const body={

        hostname:document.getElementById("hostnameInput").value,
        environment:document.getElementById("environmentInput").value,
        owner:document.getElementById("ownerInput").value,
        status:document.getElementById("statusInput").value

    };

    await fetch("/api/servers",{

        method:"POST",

        headers:{
            "Content-Type":"application/json"
        },

        body:JSON.stringify(body)

    });

    loadServers();

}

async function deleteServer(id){

    await fetch("/api/servers?id="+id,{

        method:"DELETE"

    });

    loadServers();

}

loadRuntime();
loadServers();

setInterval(loadRuntime,5000);
