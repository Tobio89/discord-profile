import { component$ } from "@builder.io/qwik";
import { routeLoader$, type DocumentHead } from "@builder.io/qwik-city";

export const useAuthGuard = routeLoader$(async ({ cookie }) => {
  const session = cookie.get("session")?.value;

  if (!session) {
    return false;
  }

  const res = await fetch("http://localhost:4455/check-token", {
    headers: {
      Cookie: `session=${session}`,
    },
  });

  if (!res.ok) {
    return false;
  }

  return true;
});

export default component$(() => {
  const hasLoggedIn = useAuthGuard();

  return (
    <>
      <nav class="nav-bar">
        <a href="/">Home</a>
        {hasLoggedIn.value && <a href="/dashboard">Dashboard</a>}
      </nav>
      <main class="container">
        <h1>Discord Profile</h1>
        <div>
          <p>
            It connects to a Discord server via a Bot to provide a detailed
            profile page for users!
          </p>
          <p>
            To log in, visit the discord server, and use <code>/login</code> to
            get a login link.
          </p>
        </div>
      </main>
    </>
  );
});

export const head: DocumentHead = {
  title: "Discord Profile",
  meta: [
    {
      name: "description",
      content: "A profile page connected to Discord",
    },
  ],
};
