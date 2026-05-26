import { useEffect } from "react";
import { initTabManager } from "@utils/tabManager";
import { Header, Footer } from "@layout/index";
import { Home, Workout, Contacts, Nutrition, Profile } from "@pages/index";
import "@styles/globals.scss";

function App() {
  useEffect(() => {
    initTabManager();

    return () => {
      const tabs = document.querySelectorAll(".footer__button");
      tabs.forEach((tab) => {
        const newTab = tab.cloneNode(true);
        tab.parentNode?.replaceChild(newTab, tab);
      });
    };
  }, []);

  return (
    <>
      <Header />
      <main>
        <Home />
        <Workout />
        <Contacts />
        <Nutrition />
        <Profile />
      </main>
      <Footer />
    </>
  );
}

export default App;
