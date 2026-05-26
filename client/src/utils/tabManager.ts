interface TabManagerConfig {
  containers: NodeListOf<Element>;
  tabs: NodeListOf<Element>;
  indicator: Element | null;
  header: Element | null;
}

interface TabOrder {
  [key: string]: number;
}

class TabManager {
  private config: TabManagerConfig;
  private currentTabId: string = "";
  private isAnimating: boolean = false;
  private tabOrder: TabOrder;

  constructor() {
    this.config = {
      containers: document.querySelectorAll(".section"),
      header: document.querySelector(".header"),
      tabs: document.querySelectorAll(".footer__button"),
      indicator: document.querySelector(".footer__indicator"),
    };

    this.tabOrder = {
      home: 0,
      workout: 1,
      contacts: 2,
      nutrition: 3,
      profile: 4,
    };

    this.init();
  }

  private init(): void {
    this.config.tabs.forEach((tab) => {
      tab.addEventListener("click", () => this.switchTab(tab));
    });
    this.setInitialState();
  }

  private getDirection(newTabId: string): "left" | "right" {
    const currentIndex = this.tabOrder[this.currentTabId] ?? -1;
    const newIndex = this.tabOrder[newTabId] ?? -1;

    if (currentIndex === -1) return "right";
    return newIndex > currentIndex ? "right" : "left";
  }

  private async switchTab(clickedTab: Element): Promise<void> {
    if (this.isAnimating) return;

    const newTabId = clickedTab.getAttribute("data-tab");
    if (!newTabId || newTabId === this.currentTabId) return;

    this.isAnimating = true;

    this.updateIndicator(clickedTab);

    this.updateHeaderTitle(newTabId);

    this.config.tabs.forEach((tab) => {
      tab.classList.remove("footer__button--active", "active");
    });
    clickedTab.classList.add("footer__button--active", "active");

    const direction = this.getDirection(newTabId);

    await this.animateContainerSwitch(newTabId, direction);

    this.currentTabId = newTabId;
    this.isAnimating = false;
  }

  private async animateContainerSwitch(
    newTabId: string,
    direction: "left" | "right",
  ): Promise<void> {
    const currentContainer = document.getElementById(
      `${this.currentTabId}-container`,
    );
    const newContainer = document.getElementById(`${newTabId}-container`);

    if (!newContainer) {
      this.isAnimating = false;
      return;
    }

    if (!currentContainer) {
      this.config.containers.forEach((container) => {
        (container as HTMLElement).style.display = "none";
        container.classList.remove("active");
      });
      newContainer.style.display = "flex";
      requestAnimationFrame(() => {
        newContainer.classList.add("active");
      });
      return;
    }
    const exitDirection = direction === "right" ? "left" : "right";

    currentContainer.style.display = "flex";
    currentContainer.classList.add(`tab-transition-exit-${exitDirection}`);

    newContainer.style.display = "flex";
    newContainer.classList.add(`tab-transition-enter-${direction}`);

    await new Promise((resolve) => requestAnimationFrame(resolve));

    currentContainer.classList.add("tab-transition-exit-active");

    newContainer.classList.remove(`tab-transition-enter-${direction}`);
    newContainer.classList.add("tab-transition-enter-active");

    await Promise.race([
      new Promise((resolve) => {
        currentContainer.addEventListener(
          "transitionend",
          () => resolve(null),
          {
            once: true,
          },
        );
      }),
      new Promise((resolve) => setTimeout(resolve, 500)),
    ]);

    currentContainer.classList.remove(
      "tab-transition-exit-active",
      `tab-transition-exit-${exitDirection}`,
    );
    currentContainer.style.display = "none";
    currentContainer.classList.remove("active");

    await Promise.race([
      new Promise((resolve) => {
        newContainer.addEventListener("transitionend", () => resolve(null), {
          once: true,
        });
      }),
      new Promise((resolve) => setTimeout(resolve, 500)),
    ]);

    newContainer.classList.remove(
      "tab-transition-enter",
      "tab-transition-enter-active",
      `tab-transition-enter-${direction}`,
    );
    newContainer.classList.add("active");
  }

  private updateHeaderTitle(tabId: string): void {
    const sectionNameElement = document.getElementById("sectionName");
    if (!sectionNameElement) return;

    const titles: Record<string, string> = {
      home: "Главная",
      workout: "Тренировки",
      contacts: "Контакты",
      nutrition: "Питание",
      profile: "Профиль",
    };

    sectionNameElement.classList.add("header-flip");

    setTimeout(() => {
      sectionNameElement.textContent = titles[tabId] || tabId;
      sectionNameElement.classList.remove("header-flip");
    }, 150);
  }

  private showContainer(tabId: string): void {
    this.config.containers.forEach((container) => {
      (container as HTMLElement).style.display = "none";
      container.classList.remove("active");
    });

    const container = document.getElementById(`${tabId}-container`);
    if (container) {
      container.style.display = "flex";
      container.classList.add("active");
    }
  }

  private updateIndicator(tab: Element): void {
    const { indicator } = this.config;
    if (!indicator) return;

    const tabRect = tab.getBoundingClientRect();
    const listRect = tab.closest(".footer__list")?.getBoundingClientRect();

    if (listRect) {
      const indicatorElement = indicator as HTMLElement;
      const offsetLeft = tabRect.left - listRect.left;
      const marginLeft = tabRect.width / 2;

      indicatorElement.style.left = `${offsetLeft - marginLeft}px`;
      indicatorElement.style.marginLeft = `${marginLeft + 5}px`;
    }
  }

  private setInitialState(): void {
    let activeTab = document.querySelector(".footer__button--active");

    if (!activeTab && this.config.tabs.length > 0) {
      activeTab = this.config.tabs[0];
      activeTab.classList.add("footer__button--active", "active");
    }

    if (activeTab) {
      const tabId = activeTab.getAttribute("data-tab");
      if (tabId) {
        this.currentTabId = tabId;
        this.showContainer(tabId);
        this.updateIndicator(activeTab);
        this.updateHeaderTitle(tabId);
      }
    }
  }
}

export const initTabManager = (): TabManager => new TabManager();
export default initTabManager;
