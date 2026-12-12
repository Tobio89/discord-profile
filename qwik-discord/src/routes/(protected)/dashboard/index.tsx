import { component$, useVisibleTask$ } from "@builder.io/qwik";
import { routeLoader$, type DocumentHead } from "@builder.io/qwik-city";

type ProfileResponse = {
  error: boolean;
  message: string;
  data: {
    username: string;
  };
};

export const useProfileData = routeLoader$(async (request) => {
  const session = request.cookie.get("session")?.value;

  if (!session) {
    throw request.redirect(302, "/login?error=missing-token");
  }

  const response = await fetch("http://localhost:4455/me/profile/auserid", {
    headers: {
      Cookie: `session=${session}`,
    },
  });
  if (!response.ok) {
    try {
      const data = await response.json();
      console.log("response JSON", data);
    } catch (e) {
      console.log("e while reading JSON", e);
    }
    throw request.error(500, "Failed to fetch user data");
  }

  const result: ProfileResponse = await response.json();
  return result.data;
});

export default component$(() => {
  console.log("dashhhh");
  const myProfileData = useProfileData();
  console.log("myProfileData", myProfileData);

  useVisibleTask$(() => {
    console.log("myProfileData", myProfileData.value.username);
  });

  return (
    <>
      <nav class="nav-bar">
        <a href="/">Home</a>
      </nav>
      <main class="container">
        <h1>Discord Profile: User Page</h1>
        <h3>Username: {myProfileData.value.username}</h3>
        <div>
          <p>If you are here, you've probably logged in!</p>
        </div>
      </main>
    </>
  );
});
export const head: DocumentHead = {
  title: "Discord Profile: DASH",
};
