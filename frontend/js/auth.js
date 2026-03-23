const form = document.getElementById("loginForm")

form.addEventListener("submit", async (e) => {

    e.preventDefault()

    const name = document.getElementById("name").value
    const password = document.getElementById("password").value

    const res = await fetch("http://localhost:8080/login", {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({
            name,
            password
        })
    })

    if(res.ok){

        const data = await res.json()

        localStorage.setItem("user_id", data.id)
        localStorage.setItem("user_role", data.role)

        window.location = "/projects.html"

    }else{

        document.getElementById("error").innerText = "Неверный логин или пароль"

    }

})
