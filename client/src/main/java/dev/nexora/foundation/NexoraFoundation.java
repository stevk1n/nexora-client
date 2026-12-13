package dev.nexora.foundation;

import net.fabricmc.api.ClientModInitializer;

public final class NexoraFoundation implements ClientModInitializer {
    @Override
    public void onInitializeClient() {
        System.getLogger(NexoraFoundation.class.getName()).log(
                System.Logger.Level.INFO, "Nexora Foundation client entrypoint initialized");
    }
}
